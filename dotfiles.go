package main

import (
	"bytes"
	"debug/buildinfo"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"
)

// shellenv takes over a machine set up with guettli/dotfiles, the project
// shellenv was forked from and merged back into. `shellenv apply`
//
//   - imports dotfiles' config: profile and orgs into
//     ~/.config/shellenv/config.toml, name and personal_email into ~/.gitconfig,
//   - removes the files dotfiles wrote. Unchanged ones (the same as in
//     dotfiles' installed_cache) go, edited ones stay, like retiredConfigs.
//     A file shellenv writes too (~/.config/git/config, ...) is then written
//     by shellenv,
//   - turns dotfiles' ~/.bashrc into the user's own again, with the shellenv
//     block on top (bashrc.go),
//   - removes the dotfiles program and ~/.config/dotfiles (to the backup).
//
// The user's own files (~/.bashrc.local, ~/.config/shell/local.sh,
// ~/.zshrc.local) stay; shellenv's bashrc loads the first two. Without
// dotfiles all of this does nothing.

const (
	dotfilesManagedHeader = "# DO NOT EDIT\n# Managed by dotfiles: https://github.com/guettli/dotfiles\n"
	dotfilesBashrcKey     = "templates/bash/.bashrc"
	dotfilesZshrcKey      = "templates/zsh/.zshrc"
	dotfilesOrgKey        = "templates/git/gitconfig-org-"
	dotfilesModule        = "github.com/guettli/dotfiles"
)

// The mise tools which installed the dotfiles program.
var dotfilesMiseTools = []string{"github:guettli/dotfiles", "go:" + dotfilesModule}

// dotfilesFiles maps dotfiles' cache keys (the template paths) to the files
// they were written to, below the home directory.
var dotfilesFiles = map[string]string{
	"templates/mise/dotfiles.toml":           ".config/mise/conf.d/dotfiles.toml",
	dotfilesBashrcKey:                        ".bashrc",
	"templates/shell/common.sh":              ".config/shell/common.sh",
	"templates/shell/profile.sh":             ".config/shell/profile.sh",
	"templates/starship/starship.toml":       ".config/starship.toml",
	"templates/atuin/config.toml":            ".config/atuin/config.toml",
	"templates/direnv/direnv.toml":           ".config/direnv/direnv.toml",
	"templates/ripgrep/ripgreprc":            ".config/ripgrep/ripgreprc",
	"templates/git/config":                   ".config/git/config",
	"templates/git/profile":                  ".config/git/profile",
	"templates/git/hooks/prepare-commit-msg": ".config/git/hooks/prepare-commit-msg",
	"templates/git/hooks/pre-commit":         ".config/git/hooks/pre-commit",
	"templates/tmux/tmux.conf":               ".tmux.conf",
	dotfilesZshrcKey:                         ".zshrc",
	"templates/zsh/plugins.txt":              ".config/zsh/plugins.txt",
	"templates/tealdeer/config.toml":         ".config/tealdeer/config.toml",
}

// The ~/.bash_profile versions dotfiles created (on macOS and Windows).
const (
	dotfilesBashProfile = `# Created by dotfiles: login shells (macOS Terminal, MSYS2 and Git Bash
# terminals) read this file instead of ~/.bashrc. It is yours; dotfiles does not
# change it again.
[ -f ~/.bashrc ] && . ~/.bashrc
`
	dotfilesBashProfileV1 = `# Created by dotfiles: login shells (MSYS2 and Git Bash terminals) read this
# file instead of ~/.bashrc. It is yours; dotfiles does not change it again.
[ -f ~/.bashrc ] && . ~/.bashrc
`
)

func dotfilesStateDir(homeDir string) string {
	return filepath.Join(homeDir, ".local", "state", "dotfiles")
}

func dotfilesCacheDir(homeDir string) string {
	return filepath.Join(dotfilesStateDir(homeDir), "installed_cache")
}

func dotfilesMiseConf(homeDir string) string {
	return filepath.Join(homeDir, ".config", "mise", "conf.d", "dotfiles.toml")
}

func dotfilesConfigDir(homeDir string) string {
	return filepath.Join(homeDir, ".config", "dotfiles")
}

// dotfilesDest is the file dotfiles wrote for a cache key, "" if unknown.
func dotfilesDest(homeDir, key string) string {
	if name, ok := strings.CutPrefix(key, dotfilesOrgKey); ok && name != "" && !strings.ContainsAny(name, `/\`) {
		return filepath.Join(homeDir, ".gitconfig-org-"+name)
	}
	if rel, ok := dotfilesFiles[key]; ok {
		return filepath.Join(homeDir, filepath.FromSlash(rel))
	}
	return ""
}

// dotfilesCacheKeys lists the known keys in dotfiles' installed_cache.
func dotfilesCacheKeys(homeDir string) []string {
	root := dotfilesCacheDir(homeDir)
	var keys []string
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return nil
		}
		key := filepath.ToSlash(rel)
		if dotfilesDest(homeDir, key) != "" {
			keys = append(keys, key)
		}
		return nil
	})
	sort.Strings(keys)
	return keys
}

func isDotfilesBashrc(b []byte) bool {
	return bytes.HasPrefix(b, []byte(dotfilesManagedHeader))
}

// dotfilesBashrc describes dotfiles' ~/.bashrc for migrateLegacyBashrc. An
// edited one is saved in shellenv's backup.
func dotfilesBashrc(homeDir, rc, cacheDir string) oldBashrc {
	dcache := dotfilesCacheDir(homeDir)
	return oldBashrc{
		by:        "dotfiles",
		cacheFile: filepath.Join(dcache, filepath.FromSlash(dotfilesBashrcKey)),
		original:  backupPath(dcache, rc),
		saveTo:    backupPath(cacheDir, rc),
	}
}

// dotfilesConfig is ~/.config/dotfiles/config.toml.
type dotfilesConfig struct {
	Name          string `toml:"name"`
	PersonalEmail string `toml:"personal_email"`
	Shell         string `toml:"shell"`
	Profile       string `toml:"profile"`
	Orgs          []struct {
		URL   string `toml:"url"`
		Email string `toml:"email"`
	} `toml:"orgs"`
}

// dotfilesProgram is an installed dotfiles program: by mise (tool) or a file
// (path: install.sh's ~/.local/bin/dotfiles, `go install`'s ~/go/bin).
type dotfilesProgram struct {
	tool string
	path string
}

func (p dotfilesProgram) String() string {
	if p.tool != "" {
		return "mise: " + p.tool
	}
	return tildePath(p.path)
}

// findDotfilesPrograms finds the dotfiles program. Files only count if they
// are dotfiles' Go program (by its build info), so nothing else named
// dotfiles is removed.
func findDotfilesPrograms(homeDir string) []dotfilesProgram {
	found, _ := findDotfilesProgramsOK(homeDir)
	return found
}

// findDotfilesProgramsOK is findDotfilesPrograms; ok is false if mise is
// installed but could not tell its tools.
func findDotfilesProgramsOK(homeDir string) (found []dotfilesProgram, ok bool) {
	ok = true
	// Without mise, no program is installed with it.
	if _, err := exec.LookPath("mise"); err == nil {
		tools, err := miseLsAll(homeDir)
		ok = err == nil
		for _, tool := range dotfilesMiseTools {
			if len(tools[tool]) > 0 {
				found = append(found, dotfilesProgram{tool: tool})
			}
		}
	}
	for _, path := range dotfilesProgramPaths(homeDir) {
		if isDotfilesBinary(path) {
			found = append(found, dotfilesProgram{path: path})
		}
	}
	return found, ok
}

// dotfilesProgramPaths are where install.sh and `go install` put dotfiles.
// On Windows also a program renamed by an earlier apply because it ran.
func dotfilesProgramPaths(homeDir string) []string {
	dirs := []string{filepath.Join(homeDir, ".local", "bin"), filepath.Join(homeDir, "go", "bin")}
	if d := os.Getenv("GOBIN"); d != "" {
		dirs = append(dirs, d)
	}
	for _, d := range filepath.SplitList(os.Getenv("GOPATH")) {
		if d != "" {
			dirs = append(dirs, filepath.Join(d, "bin"))
		}
	}
	names := []string{"dotfiles"}
	if runtime.GOOS == "windows" {
		names = []string{"dotfiles.exe", "dotfiles.exe.old"}
	}
	var paths []string
	for _, d := range dirs {
		for _, n := range names {
			p := filepath.Clean(filepath.Join(d, n))
			if !slices.ContainsFunc(paths, func(q string) bool { return q == p || (runtime.GOOS == "windows" && samePath(p, q)) }) {
				paths = append(paths, p)
			}
		}
	}
	return paths
}

func isDotfilesBinary(path string) bool {
	info, err := buildinfo.ReadFile(path)
	return err == nil && info.Path == dotfilesModule
}

// miseLsAll is `mise ls -J`: every tool mise knows, with its versions.
func miseLsAll(homeDir string) (map[string][]miseLsEntry, error) {
	if _, err := exec.LookPath("mise"); err != nil {
		return nil, err
	}
	cmd := exec.Command("mise", "ls", "-J")
	cmd.Dir = homeDir
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	var tools map[string][]miseLsEntry
	if err := json.Unmarshal(out, &tools); err != nil {
		return nil, err
	}
	return tools, nil
}

func miseLsTool(homeDir, tool string) ([]miseLsEntry, error) {
	cmd := exec.Command("mise", "ls", tool, "-J")
	cmd.Dir = homeDir
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	var entries []miseLsEntry
	if err := json.Unmarshal(out, &entries); err != nil {
		return nil, err
	}
	return entries, nil
}

// dotfilesConfigPath is dotfiles' config file.
func dotfilesConfigPath(homeDir string) string {
	return filepath.Join(dotfilesConfigDir(homeDir), "config.toml")
}

// readDotfilesConfig reads dotfiles' config. ok is false if there is no such
// file, or it is not dotfiles' (~/.config/dotfiles is a common name for
// one's own dotfiles repository): it must parse and have only dotfiles' keys.
func readDotfilesConfig(homeDir string) (dc dotfilesConfig, ok bool) {
	data, err := os.ReadFile(dotfilesConfigPath(homeDir))
	if err != nil {
		return dc, false
	}
	md, err := toml.Decode(string(data), &dc)
	if err != nil || len(md.Undecoded()) > 0 || len(md.Keys()) == 0 {
		return dotfilesConfig{}, false
	}
	return dc, true
}

// dotfilesLeftovers lists what is left of a dotfiles install, for doctor
// and to tell whether apply has anything to take over. Only real traces of
// dotfiles count, not a directory of that name.
func dotfilesLeftovers(homeDir string) []string {
	return dotfilesLeftoversWith(homeDir, findDotfilesPrograms(homeDir))
}

func dotfilesLeftoversWith(homeDir string, programs []dotfilesProgram) []string {
	var left []string
	for _, p := range programs {
		left = append(left, "the program ("+p.String()+")")
	}
	if _, ok := readDotfilesConfig(homeDir); ok {
		left = append(left, tildePath(dotfilesConfigPath(homeDir)))
	}
	if n := len(dotfilesCacheKeys(homeDir)); n > 0 {
		left = append(left, fmt.Sprintf("%d file(s) written by dotfiles", n))
	}
	if b, err := os.ReadFile(filepath.Join(homeDir, ".bashrc")); err == nil && isDotfilesBashrc(b) {
		left = append(left, "~/.bashrc written by dotfiles")
	}
	return left
}

// takeover moves a dotfiles install to shellenv, in three steps of apply
// (and diff, which only prints what apply would do).
type takeover struct {
	homeDir, cacheDir, command string
	active                     bool
	cfg                        *dotfilesConfig
	// keepConfig: ~/.config/dotfiles has something shellenv could not take
	// over, it stays.
	keepConfig bool
	zsh        bool
	failed     bool
	// installed: dotfiles' program or state directory was there, so
	// ~/.cache/dotfiles is dotfiles' cache.
	installed bool
	programs  []dotfilesProgram
	// programsKnown: the search for programs worked (mise answered).
	programsKnown bool
	// skip: shellenv must not write these files this time, taking them
	// over from dotfiles failed.
	skip map[string]bool
	// identity: the git settings importIdentity sets (diff: would set).
	identity map[string]bool
}

func newTakeover(homeDir, cacheDir, command string) *takeover {
	t := &takeover{homeDir: homeDir, cacheDir: cacheDir, command: command, skip: map[string]bool{}, identity: map[string]bool{}}
	t.programs, t.programsKnown = findDotfilesProgramsOK(homeDir)
	t.active = len(dotfilesLeftoversWith(homeDir, t.programs)) > 0
	t.installed = len(t.programs) > 0 || fileExists(dotfilesStateDir(homeDir))
	return t
}

func (t *takeover) apply() bool { return t.command == "apply" }

// importConfig takes profile and orgs from dotfiles' config into
// ~/.config/shellenv/config.toml, if that does not exist. It runs before
// shellenv reads its config. For diff it returns the config apply would
// write.
func (t *takeover) importConfig() *UserConfig {
	if !t.active {
		return nil
	}
	fmt.Println("🔄 Taking over from dotfiles (guettli/dotfiles)...")
	path := dotfilesConfigPath(t.homeDir)
	if !fileExists(path) {
		return nil
	}
	dc, ok := readDotfilesConfig(t.homeDir)
	if !ok {
		fmt.Printf("⚠️  %s is not dotfiles' config (or can't be read): not imported, it stays\n", tildePath(path))
		t.keepConfig = true
		return nil
	}
	t.cfg = &dc
	t.zsh = dc.Shell == "zsh"
	if dc.Profile == "" && len(dc.Orgs) == 0 {
		return nil
	}
	target := userConfigPath(t.homeDir)
	if _, err := os.Stat(target); err == nil {
		fmt.Printf("   %s exists: dotfiles' profile and orgs are not imported\n", tildePath(target))
		return nil
	}
	// What shellenv can't use is left out (dotfiles checked less); the
	// rest is imported. ~/.config/dotfiles goes to the backup anyway.
	if dc.Profile != "" {
		if _, err := parseUserConfig(dotfilesConfigToml(dotfilesConfig{Profile: dc.Profile}), tildePath(target)); err != nil {
			fmt.Printf("⚠️  not imported from %s: %v\n", tildePath(path), err)
			dc.Profile = ""
		}
	}
	orgs := dc.Orgs[:0:0]
	for _, o := range dc.Orgs {
		one := dotfilesConfig{Orgs: append(orgs[:len(orgs):len(orgs)], o)}
		if _, err := parseUserConfig(dotfilesConfigToml(one), tildePath(target)); err != nil {
			fmt.Printf("⚠️  not imported from %s: %v\n", tildePath(path), err)
			continue
		}
		orgs = append(orgs, o)
	}
	dc.Orgs = orgs
	if dc.Profile == "" && len(dc.Orgs) == 0 {
		return nil
	}
	content := dotfilesConfigToml(dc)
	cfg, err := parseUserConfig(content, tildePath(target))
	if err != nil {
		fmt.Printf("⚠️  dotfiles' profile and orgs (%s) can't be imported: %v\n", tildePath(path), err)
		t.keepConfig = true
		return nil
	}
	what := describeConfig(cfg)
	if !t.apply() {
		fmt.Printf("➕ would create %s from dotfiles' config (%s)\n", tildePath(target), what)
		return &cfg
	}
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		fmt.Printf("❌ %v\n", err)
		t.keepConfig, t.failed = true, true
		return nil
	}
	if err := writeFileAtomic(target, content, 0644); err != nil {
		fmt.Printf("❌ %v\n", err)
		t.keepConfig, t.failed = true, true
		return nil
	}
	fmt.Printf("✅ Created %s from dotfiles' config (%s)\n", tildePath(target), what)
	return nil
}

func describeConfig(cfg UserConfig) string {
	var parts []string
	if cfg.Profile != "" {
		parts = append(parts, "profile "+cfg.Profile)
	}
	if n := len(cfg.Orgs); n == 1 {
		parts = append(parts, "1 org")
	} else if n > 1 {
		parts = append(parts, fmt.Sprintf("%d orgs", n))
	}
	return strings.Join(parts, ", ")
}

// dotfilesConfigToml is shellenv's config.toml for dotfiles' profile and orgs.
func dotfilesConfigToml(dc dotfilesConfig) []byte {
	var b strings.Builder
	b.WriteString("# shellenv's config, imported from ~/.config/dotfiles/config.toml.\n")
	b.WriteString("# See https://guettli.github.io/shellenv/reference/#config-file\n")
	if dc.Profile != "" {
		fmt.Fprintf(&b, "profile = %s\n", tomlString(dc.Profile))
	}
	for _, o := range dc.Orgs {
		fmt.Fprintf(&b, "\n[[orgs]]\nurl = %s\nemail = %s\n", tomlString(o.URL), tomlString(o.Email))
	}
	return []byte(b.String())
}

// tomlString quotes s as a TOML basic string. parseUserConfig rejects
// control characters in the values.
func tomlString(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}

// takeFiles runs before shellenv writes its files: it sets the git identity
// from dotfiles' config, removes dotfiles' files and its ~/.bash_profile.
// managed are the files shellenv writes.
func (t *takeover) takeFiles(managed []Config) error {
	if !t.active {
		return nil
	}
	var errs []error
	gitDest := filepath.Join(t.homeDir, ".config", "git", "config")
	// Without the identity in ~/.gitconfig, dotfiles' ~/.config/git/config
	// (which has it) stays this time, and shellenv does not write it.
	if err := t.importIdentity(); err != nil {
		t.keepConfig = true
		t.skip[gitDest] = true
		errs = append(errs, err)
	}
	shared := map[string]bool{}
	for _, c := range managed {
		shared[c.Destination] = true
	}
	dcache := dotfilesCacheDir(t.homeDir)
	keys := dotfilesCacheKeys(t.homeDir)
	if len(keys) > 0 && len(t.programs) == 0 && t.programsKnown && t.apply() {
		fmt.Println("⚠️  dotfiles' files are here, but not the dotfiles program. If something else runs")
		fmt.Println("   dotfiles (a timer, `go run github.com/guettli/dotfiles@latest`), it writes them")
		fmt.Println("   again: stop it, or switch it to shellenv.")
	}
	for _, key := range keys {
		if key == dotfilesZshrcKey {
			t.zsh = true
		}
		dest := dotfilesDest(t.homeDir, key)
		if t.skip[dest] {
			continue
		}
		cacheFile := filepath.Join(dcache, filepath.FromSlash(key))
		if key == dotfilesBashrcKey {
			if b, err := os.ReadFile(dest); err == nil && isDotfilesBashrc(b) {
				continue // ensureBashrc migrates it
			}
			// ~/.bashrc is not dotfiles' any more: nothing to do but forget it.
			if t.apply() {
				if err := os.Remove(cacheFile); err != nil && !os.IsNotExist(err) {
					errs = append(errs, err)
				}
			}
			continue
		}
		if err := t.takeFile(dest, cacheFile, shared[dest]); err != nil {
			// Not shellenv's to write now: it would back up dotfiles'
			// file as the user's.
			t.skip[dest] = true
			errs = append(errs, fmt.Errorf("%s: %w", tildePath(dest), err))
		}
	}
	if err := t.replaceBashProfile(); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

// takeFile removes one file dotfiles wrote, if it is unchanged, like
// removeRetired does. shared: shellenv writes the same file, so it does not
// count as removed, and the user's version from before dotfiles goes to
// shellenv's backup (uninstall restores it from there).
func (t *takeover) takeFile(dest, cacheFile string, shared bool) error {
	cached, err := os.ReadFile(cacheFile)
	if err != nil {
		return err
	}
	info, err := os.Lstat(dest)
	exists := err == nil
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	var current []byte
	if exists && info.Mode().IsRegular() {
		if current, err = os.ReadFile(dest); err != nil {
			return err
		}
	}
	unchanged := exists && info.Mode().IsRegular() && bytes.Equal(current, cached)
	bak := backupPath(dotfilesCacheDir(t.homeDir), dest)

	if !t.apply() {
		switch {
		case unchanged && shared:
			fmt.Printf("🗑  would replace %s (written by dotfiles) by shellenv's\n", tildePath(dest))
		case unchanged:
			fmt.Printf("🗑  would remove %s (written by dotfiles)\n", tildePath(dest))
		case exists && !shared:
			fmt.Printf("   would keep %s (written by dotfiles, edited by hand)\n", tildePath(dest))
		}
		return nil
	}

	if unchanged {
		if err := os.Remove(dest); err != nil {
			return err
		}
		if !shared {
			fmt.Printf("🗑  removed %s (written by dotfiles)\n", tildePath(dest))
		}
		exists = false
	} else if exists && !shared && dest == dotfilesMiseConf(t.homeDir) {
		fmt.Printf("⚠️  kept %s (written by dotfiles, edited by hand). mise still loads it, so the tools are pinned twice: move what you need to ~/.config/mise/config.toml, then delete it\n", tildePath(dest))
	} else if exists && !shared {
		fmt.Printf("   kept %s (written by dotfiles, edited by hand). shellenv does not use it: move what you need, then delete it\n", tildePath(dest))
	}
	// An edited shared file: processConfig backs it up and replaces it (or
	// stops, for ~/.config/git/config).
	if !exists {
		if b, err := os.ReadFile(bak); err == nil && hasManagedHeader(b, managedHeader) {
			// shellenv's own file, which dotfiles replaced (it ran again
			// after a takeover): not the user's.
			if err := os.Remove(bak); err != nil {
				return err
			}
		} else if _, err := os.Lstat(bak); err == nil {
			if shared {
				// shellenv replaces the file now: its backup holds the
				// user's version from before.
				sbak := backupPath(t.cacheDir, dest)
				if _, err := os.Lstat(sbak); os.IsNotExist(err) {
					if err := moveFile(bak, sbak); err != nil {
						return err
					}
				}
			} else {
				if err := moveFile(bak, dest); err != nil {
					return err
				}
				fmt.Printf("↩️  restored %s (your version from before dotfiles)\n", tildePath(dest))
			}
		}
	}
	if err := os.Remove(cacheFile); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// importIdentity sets user.name and user.email in ~/.gitconfig. dotfiles
// kept them in ~/.config/git/config, which shellenv replaces. They come
// from dotfiles' config, or from that file while dotfiles still owns it.
// Values already in ~/.gitconfig win.
func (t *takeover) importIdentity() error {
	values := map[string]string{}
	if t.cfg != nil {
		values["user.name"], values["user.email"] = t.cfg.Name, t.cfg.PersonalEmail
	}
	gitDir := filepath.Join(t.homeDir, ".config", "git", "config")
	fromGit := false
	if b, err := os.ReadFile(gitDir); err == nil && hasManagedHeader(b, dotfilesManagedHeader) {
		fromGit = true
	}
	if values["user.name"] == "" && values["user.email"] == "" && !fromGit {
		return nil
	}
	if _, err := exec.LookPath("git"); err != nil {
		return fmt.Errorf("git is not installed: can't move your name and email from dotfiles to ~/.gitconfig")
	}
	path := filepath.Join(t.homeDir, ".gitconfig")
	get := func(file, key string) string {
		out, err := exec.Command("git", "config", "--file", file, key).Output()
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(out))
	}
	for _, key := range []string{"user.name", "user.email"} {
		value, from := values[key], "dotfiles' config"
		if value == "" && fromGit {
			value, from = get(gitDir, key), "dotfiles' ~/.config/git/config"
		}
		if value == "" || get(path, key) != "" {
			continue
		}
		t.identity[key] = true
		if !t.apply() {
			fmt.Printf("➕ would set git %s to %q in ~/.gitconfig (from %s)\n", key, value, from)
			continue
		}
		if err := ensureUserGitconfig(path, t.command); err != nil {
			return err
		}
		if out, err := exec.Command("git", "config", "--file", path, key, value).CombinedOutput(); err != nil {
			return fmt.Errorf("git config --file ~/.gitconfig %s: %v: %s", key, err, strings.TrimSpace(string(out)))
		}
		fmt.Printf("✅ Set git %s to %q in ~/.gitconfig (from %s)\n", key, value, from)
	}
	return nil
}

// replaceBashProfile replaces the ~/.bash_profile dotfiles created, if
// unchanged, by shellenv's (which also loads Homebrew). Not removed: a
// ~/.profile created later would then be read instead, without ~/.bashrc.
func (t *takeover) replaceBashProfile() error {
	path := filepath.Join(t.homeDir, ".bash_profile")
	b, err := os.ReadFile(path)
	if err != nil || (string(b) != dotfilesBashProfile && string(b) != dotfilesBashProfileV1) {
		return nil
	}
	if !t.apply() {
		fmt.Printf("~  would replace %s (written by dotfiles) by shellenv's\n", tildePath(path))
		return nil
	}
	if err := writeFileAtomic(path, []byte(bashProfile), 0644); err != nil {
		return err
	}
	fmt.Printf("✅ Replaced %s (written by dotfiles) by shellenv's\n", tildePath(path))
	return nil
}

// finish runs after shellenv wrote its files: it removes the dotfiles
// program, dotfiles' caches, and ~/.config/dotfiles (to shellenv's backup).
// A program that can't be removed now (it runs, on Windows) is only a
// warning: the next apply removes it.
func (t *takeover) finish() error {
	if !t.active {
		return nil
	}
	for _, p := range findDotfilesPrograms(t.homeDir) {
		t.removeProgram(p)
	}
	// The config goes once nothing else of dotfiles is left. diff can't
	// know what is left after apply; it predicts that every file is taken
	// over (they are, unless taking one over fails).
	moveConfig := t.cfg != nil && !t.keepConfig && !t.failed && len(t.skip) == 0
	if !t.apply() {
		if moveConfig {
			fmt.Printf("🗑  would move %s to shellenv's backup\n", tildePath(dotfilesConfigPath(t.homeDir)))
		}
		return nil
	}
	if err := t.removeCaches(); err != nil {
		return err
	}
	left := dotfilesCacheKeys(t.homeDir)
	if b, err := os.ReadFile(filepath.Join(t.homeDir, ".bashrc")); err == nil && isDotfilesBashrc(b) {
		left = append(left, dotfilesBashrcKey)
	}
	if moveConfig && len(left) == 0 {
		if err := t.backupConfigDir(); err != nil {
			return err
		}
	}
	if t.zsh {
		fmt.Println("ℹ️  dotfiles set up zsh for you. shellenv sets up bash only.")
		if fileExists(filepath.Join(t.homeDir, ".zshrc.local")) {
			fmt.Println("   bash does not read ~/.zshrc.local: move what you need to ~/.bashrc.")
		}
	}
	if bak := filepath.Join(dotfilesStateDir(t.homeDir), "backup"); fileExists(bak) {
		fmt.Printf("   dotfiles' backups of your files from before it stay in %s\n", tildePath(bak))
	}
	if len(dotfilesLeftovers(t.homeDir)) == 0 {
		fmt.Println("✅ Took over from dotfiles")
	}
	return nil
}

func (t *takeover) removeProgram(p dotfilesProgram) {
	if !t.apply() {
		fmt.Printf("🗑  would remove the dotfiles program (%s)\n", p)
		return
	}
	var err error
	if p.tool != "" {
		err = t.removeMiseTool(p.tool)
	} else {
		err = os.Remove(p.path)
		if err != nil && runtime.GOOS == "windows" && !strings.HasSuffix(p.path, ".old") {
			// A running program can't be removed on Windows, but renamed:
			// it is not on PATH any more, the next apply removes it.
			if rerr := os.Rename(p.path, p.path+".old"); rerr == nil {
				fmt.Printf("🗑  renamed the dotfiles program %s to %s (it runs; the next shellenv apply removes it)\n", tildePath(p.path), filepath.Base(p.path)+".old")
				return
			}
		}
	}
	if err != nil {
		fmt.Printf("⚠️  could not remove the dotfiles program (%s): %v. The next shellenv apply tries again\n", p, err)
		return
	}
	fmt.Printf("🗑  removed the dotfiles program (%s)\n", p)
}

// removeMiseTool removes dotfiles from mise's global config, then the
// installed versions.
func (t *takeover) removeMiseTool(tool string) error {
	run := func(args ...string) error {
		cmd := exec.Command("mise", args...)
		cmd.Dir = t.homeDir
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("mise %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
		}
		return nil
	}
	entries, err := miseLsTool(t.homeDir, tool)
	if err != nil {
		return err
	}
	if slices.ContainsFunc(entries, func(e miseLsEntry) bool { return e.Source.Path != "" }) {
		if err := run("unuse", "-g", tool); err != nil {
			return err
		}
		if entries, err = miseLsTool(t.homeDir, tool); err != nil {
			return err
		}
	}
	for _, e := range entries {
		if e.Source.Path != "" {
			return fmt.Errorf("it is still in %s: remove the line with %s there", tildePath(e.Source.Path), tool)
		}
	}
	if slices.ContainsFunc(entries, func(e miseLsEntry) bool { return e.Installed }) {
		return run("uninstall", "--all", tool)
	}
	return nil
}

// removeCaches removes what dotfiles generated: completions, zsh plugins,
// and its state directory once it holds nothing but empty directories.
func (t *takeover) removeCaches() error {
	cache := filepath.Join(t.homeDir, ".cache", "dotfiles")
	if t.installed && fileExists(cache) {
		if err := os.RemoveAll(cache); err != nil {
			return err
		}
		fmt.Printf("🗑  removed %s\n", tildePath(cache))
	}
	zdir := filepath.Join(t.homeDir, ".config", "zsh")
	if !fileExists(filepath.Join(zdir, "plugins.txt")) {
		_ = os.Remove(filepath.Join(zdir, "plugins.zsh")) // generated from plugins.txt
	}
	_ = os.Remove(zdir)
	_ = os.Remove(filepath.Join(t.homeDir, ".config", "shell"))
	state := dotfilesStateDir(t.homeDir)
	removeEmptyDirs(dotfilesCacheDir(t.homeDir))
	if !fileExists(dotfilesCacheDir(t.homeDir)) {
		_ = os.Remove(filepath.Join(state, "migrated-mise-globals"))
	}
	removeEmptyDirs(state)
	return nil
}

// backupConfigDir moves dotfiles' config files from ~/.config/dotfiles to
// shellenv's backup (a file already there with the same content is not
// saved twice), then removes the directory if it is empty. Anything else in
// it (a dotfiles repository of one's own) stays, and so do YAML configs
// next to it.
func (t *takeover) backupConfigDir() error {
	dir := dotfilesConfigDir(t.homeDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	names := []string{"config.toml", "config.yaml", "config.yml"}
	alone := !slices.ContainsFunc(entries, func(e fs.DirEntry) bool { return !slices.Contains(names, e.Name()) })
	for _, name := range names {
		path := filepath.Join(dir, name)
		if !fileExists(path) || (name != "config.toml" && !alone) {
			continue
		}
		if old, err := os.ReadFile(backupPath(t.cacheDir, path)); err == nil {
			if cur, err := os.ReadFile(path); err == nil && bytes.Equal(old, cur) {
				if err := os.Remove(path); err != nil {
					return err
				}
				continue
			}
		}
		if _, err := backupFile(t.cacheDir, path); err != nil {
			return err
		}
	}
	if os.Remove(dir) == nil {
		fmt.Printf("🗑  removed %s (its config is in %s)\n", tildePath(dir), tildePath(backupPath(t.cacheDir, dir)))
	}
	return nil
}
