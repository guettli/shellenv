package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// noMise hides a real mise (and its dotfiles install) from the code under
// test: a fake one knows no tools.
func noMise(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "mise"), []byte("#!/bin/sh\necho '{}'\n"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// dotfilesHome sets up what `dotfiles apply` leaves: cached files, written
// to their destinations.
func dotfilesHome(t *testing.T, home string, files map[string]string) {
	t.Helper()
	for key, body := range files {
		mustWrite(t, filepath.Join(dotfilesCacheDir(home), filepath.FromSlash(key)), body)
		mustWrite(t, dotfilesDest(home, key), body)
	}
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func TestDotfilesDest(t *testing.T) {
	home := filepath.FromSlash("/home/me")
	for key, want := range map[string]string{
		"templates/shell/common.sh":        "/home/me/.config/shell/common.sh",
		"templates/git/gitconfig-org-acme": "/home/me/.gitconfig-org-acme",
		"templates/git/gitconfig-org-":     "",
		"templates/git/gitconfig":          "", // ~/.gitconfig of old versions: not touched
		"templates/unknown":                "",
	} {
		if got := dotfilesDest(home, key); got != filepath.FromSlash(want) {
			t.Errorf("%s: %q, want %q", key, got, want)
		}
	}
}

// Without dotfiles, the takeover does nothing.
func TestTakeoverNoDotfiles(t *testing.T) {
	noMise(t)
	home := t.TempDir()
	tk := newTakeover(home, cacheDirFor(home), "apply")
	if tk.active {
		t.Fatal("active without dotfiles")
	}
	if tk.importConfig() != nil || tk.takeFiles(nil) != nil || tk.finish() != nil {
		t.Fatal("did something")
	}
	if entries, _ := os.ReadDir(home); len(entries) > 0 {
		t.Errorf("wrote %v", entries)
	}
}

// Unchanged files of dotfiles go, edited ones stay. Files shellenv writes
// too are removed for shellenv to write them; the user's versions from
// before dotfiles come back, or go to shellenv's backup.
func TestTakeoverFiles(t *testing.T) {
	noMise(t)
	home := t.TempDir()
	cacheDir := cacheDirFor(home)
	dotfilesHome(t, home, map[string]string{
		"templates/shell/common.sh":        "common\n",
		"templates/shell/profile.sh":       "profile\n",
		"templates/mise/dotfiles.toml":     "[tools]\n",
		"templates/starship/starship.toml": "dotfiles starship\n",
		"templates/git/config":             "[user]\n",
		"templates/git/gitconfig-org-acme": "[user]\n",
		"templates/git/gitconfig-org-old":  "[user]\n",
		"templates/zsh/.zshrc":             "zshrc\n",
	})
	dcache := dotfilesCacheDir(home)
	profile := filepath.Join(home, ".config", "shell", "profile.sh")
	mustWrite(t, profile, "profile\nexport MINE=1\n")
	starship := filepath.Join(home, ".config", "starship.toml")
	mustWrite(t, backupPath(dcache, starship), "my starship\n")
	zshrc := filepath.Join(home, ".zshrc")
	mustWrite(t, backupPath(dcache, zshrc), "my zshrc\n")
	bashProfilePath := filepath.Join(home, ".bash_profile")
	mustWrite(t, bashProfilePath, dotfilesBashProfile)

	cfg := UserConfig{Orgs: []OrgConfig{{URL: "github.com/acme", Email: "me@acme.example", Host: "github.com", Path: "acme", Name: "acme"}}}
	managed := managedConfigs(home, cfg)

	// diff changes nothing.
	tk := newTakeover(home, cacheDir, "diff")
	if !tk.active {
		t.Fatal("not active")
	}
	if err := tk.takeFiles(managed); err != nil {
		t.Fatal(err)
	}
	if !exists(filepath.Join(home, ".config", "shell", "common.sh")) || readFile(t, bashProfilePath) != dotfilesBashProfile {
		t.Fatal("diff removed a file")
	}

	tk = newTakeover(home, cacheDir, "apply")
	if err := tk.takeFiles(managed); err != nil {
		t.Fatal(err)
	}
	for _, gone := range []string{".config/shell/common.sh", ".config/mise/conf.d/dotfiles.toml", ".config/git/config", ".gitconfig-org-acme", ".gitconfig-org-old"} {
		if exists(filepath.Join(home, filepath.FromSlash(gone))) {
			t.Errorf("~/%s is still there", gone)
		}
	}
	// Replaced, not removed: a ~/.profile would be read instead.
	if readFile(t, bashProfilePath) != bashProfile {
		t.Error("dotfiles' ~/.bash_profile not replaced by shellenv's")
	}
	if readFile(t, profile) != "profile\nexport MINE=1\n" {
		t.Error("edited profile.sh not kept")
	}
	if readFile(t, zshrc) != "my zshrc\n" {
		t.Error("the user's ~/.zshrc from before dotfiles is not back")
	}
	if !tk.zsh {
		t.Error("zsh not noticed")
	}
	// starship.toml: shellenv writes it now, its backup has the user's.
	if exists(starship) || readFile(t, backupPath(cacheDir, starship)) != "my starship\n" {
		t.Error("the user's starship.toml did not go to shellenv's backup")
	}
	if keys := dotfilesCacheKeys(home); len(keys) > 0 {
		t.Errorf("cache entries left: %v", keys)
	}

	// The second time there is nothing to do.
	if err := tk.finish(); err != nil {
		t.Fatal(err)
	}
	if exists(dotfilesStateDir(home)) && exists(dcache) {
		t.Error("dotfiles' cache directory is still there")
	}
	if newTakeover(home, cacheDir, "apply").active {
		t.Errorf("still active: %v", dotfilesLeftovers(home))
	}
}

// dotfiles' config: profile and orgs go to shellenv's config, name and
// email to ~/.gitconfig, the config itself to the backup.
func TestTakeoverImportsConfig(t *testing.T) {
	home := gitHome(t)
	noMise(t)
	cacheDir := cacheDirFor(home)
	dcfg := filepath.Join(dotfilesConfigDir(home), "config.toml")
	mustWrite(t, dcfg, `name = "Jane Doe"
personal_email = "jane@example.com"
shell = "zsh"
profile = "guettli"

[[orgs]]
url = "github.com/acme"
email = "jane@acme.example"
`)
	// diff: nothing written, but the config apply would write is used.
	tk := newTakeover(home, cacheDir, "diff")
	got := tk.importConfig()
	if got == nil || got.Profile != "guettli" || len(got.Orgs) != 1 || got.Orgs[0].Name != "acme" {
		t.Fatalf("diff config: %+v", got)
	}
	if err := tk.takeFiles(nil); err != nil {
		t.Fatal(err)
	}
	if err := tk.finish(); err != nil {
		t.Fatal(err)
	}
	if exists(userConfigPath(home)) || exists(filepath.Join(home, ".gitconfig")) || !exists(dcfg) {
		t.Fatal("diff changed files")
	}

	tk = newTakeover(home, cacheDir, "apply")
	if tk.importConfig() != nil {
		t.Error("apply returned a config")
	}
	cfg, err := loadUserConfig(home)
	if err != nil || cfg.Profile != "guettli" || len(cfg.Orgs) != 1 || cfg.Orgs[0].Email != "jane@acme.example" {
		t.Fatalf("imported config: %+v, %v", cfg, err)
	}
	if err := tk.takeFiles(nil); err != nil {
		t.Fatal(err)
	}
	if err := tk.finish(); err != nil {
		t.Fatal(err)
	}
	if !tk.zsh {
		t.Error("shell = zsh not noticed")
	}
	for key, want := range map[string]string{"user.name": "Jane Doe", "user.email": "jane@example.com"} {
		out, _ := exec.Command("git", "config", "--file", filepath.Join(home, ".gitconfig"), key).Output()
		if strings.TrimSpace(string(out)) != want {
			t.Errorf("%s = %q", key, out)
		}
	}
	if exists(dotfilesConfigDir(home)) {
		t.Error("~/.config/dotfiles is still there")
	}
	if !strings.Contains(readFile(t, backupPath(cacheDir, dcfg)), "Jane Doe") {
		t.Error("dotfiles' config is not in the backup")
	}

	// Again (the fleet deploys dotfiles' config each time): the existing
	// shellenv config and identity win, the backup is not duplicated.
	mustWrite(t, dcfg, "name = \"Other\"\nprofile = \"guettli\"\n")
	mustWrite(t, userConfigPath(home), "# mine\n")
	tk = newTakeover(home, cacheDir, "apply")
	tk.importConfig()
	if err := tk.takeFiles(nil); err != nil {
		t.Fatal(err)
	}
	if err := tk.finish(); err != nil {
		t.Fatal(err)
	}
	if readFile(t, userConfigPath(home)) != "# mine\n" {
		t.Error("existing shellenv config overwritten")
	}
	if out, _ := exec.Command("git", "config", "--file", filepath.Join(home, ".gitconfig"), "user.name").Output(); strings.TrimSpace(string(out)) != "Jane Doe" {
		t.Errorf("user.name overwritten: %q", out)
	}
}

// A dotfiles config that does not parse stays where it is.
func TestTakeoverKeepsBrokenConfig(t *testing.T) {
	noMise(t)
	home := t.TempDir()
	dcfg := filepath.Join(dotfilesConfigDir(home), "config.toml")
	mustWrite(t, dcfg, "profile = \n")
	tk := newTakeover(home, cacheDirFor(home), "apply")
	if tk.importConfig() != nil {
		t.Error("returned a config")
	}
	if err := tk.finish(); err != nil {
		t.Fatal(err)
	}
	if !exists(dcfg) || exists(userConfigPath(home)) {
		t.Error("a config that can't be read was removed")
	}
}

// What shellenv can't use (an unknown profile, an invalid org) is left
// out, the rest is imported.
func TestTakeoverImportsValidParts(t *testing.T) {
	noMise(t)
	home := t.TempDir()
	mustWrite(t, filepath.Join(dotfilesConfigDir(home), "config.toml"), `profile = "nope"

[[orgs]]
url = "github.com/acme"
email = "no email"

[[orgs]]
url = "github.com/good"
email = "me@good.example"
`)
	tk := newTakeover(home, cacheDirFor(home), "apply")
	tk.importConfig()
	cfg, err := loadUserConfig(home)
	if err != nil || cfg.Profile != "" || len(cfg.Orgs) != 1 || cfg.Orgs[0].Name != "good" {
		t.Fatalf("imported: %+v, %v", cfg, err)
	}
	if err := tk.finish(); err != nil {
		t.Fatal(err)
	}
	if exists(dotfilesConfigDir(home)) {
		t.Error("~/.config/dotfiles not moved to the backup")
	}
}

// Without dotfiles' config, the identity comes from dotfiles'
// ~/.config/git/config before it is replaced.
func TestTakeoverIdentityFromGitConfig(t *testing.T) {
	home := gitHome(t)
	noMise(t)
	gitCfg := dotfilesManagedHeader + "\n[user]\n    name = Git Name\n    email = git@example.com\n"
	dotfilesHome(t, home, map[string]string{"templates/git/config": gitCfg})
	tk := newTakeover(home, cacheDirFor(home), "apply")
	tk.importConfig()
	if err := tk.takeFiles(managedConfigs(home, UserConfig{})); err != nil {
		t.Fatal(err)
	}
	out, _ := exec.Command("git", "config", "--file", filepath.Join(home, ".gitconfig"), "user.email").Output()
	if strings.TrimSpace(string(out)) != "git@example.com" {
		t.Errorf("user.email = %q", out)
	}
	if exists(filepath.Join(home, ".config", "git", "config")) {
		t.Error("dotfiles' git config not removed")
	}
}

// dotfiles' ~/.bashrc becomes the user's again: the version from before
// dotfiles (its backup), lines installers appended, the block on top.
func TestBashrcMigratesDotfiles(t *testing.T) {
	for _, tc := range []struct {
		name, original string
		edited         bool
	}{
		{"backup", "alias orig=1\n", false},
		{"no backup", "", false},
		{"edited", "alias orig=1\n", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			withSkel(t, "# skel\n")
			home := t.TempDir()
			cacheDir := cacheDirFor(home)
			rc := filepath.Join(home, ".bashrc")
			old := dotfilesManagedHeader + "\n# dotfiles body\n"
			dotfilesHome(t, home, map[string]string{dotfilesBashrcKey: old})
			if tc.original != "" {
				mustWrite(t, backupPath(dotfilesCacheDir(home), rc), tc.original)
			}
			current := old + "export CONDA=1\n"
			if tc.edited {
				current = dotfilesManagedHeader + "export MINE=1\n"
			}
			mustWrite(t, rc, current)
			if err := ensureBashrc(home, cacheDir, "diff"); err != nil {
				t.Fatal(err)
			}
			if readFile(t, rc) != current {
				t.Fatal("diff changed ~/.bashrc")
			}
			if err := ensureBashrc(home, cacheDir, "apply"); err != nil {
				t.Fatal(err)
			}
			got := readFile(t, rc)
			want := tc.original
			if want == "" {
				want = "# skel\n"
			}
			if !strings.HasPrefix(got, bashrcBlockStart) || !strings.Contains(got, want) || isDotfilesBashrc([]byte(got)) || strings.Contains(got, "dotfiles body") {
				t.Errorf("~/.bashrc = %q", got)
			}
			if !tc.edited && !strings.HasSuffix(got, "export CONDA=1\n") {
				t.Errorf("appended line not kept: %q", got)
			}
			if tc.edited && !strings.Contains(readFile(t, backupPath(cacheDir, rc)), "MINE") {
				t.Error("edited ~/.bashrc not saved")
			}
			if exists(filepath.Join(dotfilesCacheDir(home), filepath.FromSlash(dotfilesBashrcKey))) || exists(backupPath(dotfilesCacheDir(home), rc)) {
				t.Error("dotfiles' cache entry or backup left")
			}
			// Again: unchanged.
			if err := ensureBashrc(home, cacheDir, "apply"); err != nil {
				t.Fatal(err)
			}
			if readFile(t, rc) != got {
				t.Error("second apply changed ~/.bashrc")
			}
		})
	}
}

// shellenv's bashrc loads the files where dotfiles kept the user's settings.
func TestBashrcLoadsDotfilesLocalFiles(t *testing.T) {
	b, err := templatesFS.ReadFile(shellenvBashrcSource)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{`"$HOME/.bashrc.local"`, `"$HOME/.config/shell/local.sh"`} {
		if !strings.Contains(string(b), "source "+f) {
			t.Errorf("does not load %s", f)
		}
	}
}

// Only dotfiles' own program is removed, not another file of that name.
func TestDotfilesProgramFiles(t *testing.T) {
	noMise(t)
	home := t.TempDir()
	name := "dotfiles"
	if runtime.GOOS == "windows" {
		name = "dotfiles.exe"
	}
	other := filepath.Join(home, "go", "bin", name)
	mustWrite(t, other, "#!/bin/sh\n")
	// A Go program, but not dotfiles: this test binary.
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	local := filepath.Join(home, ".local", "bin", name)
	mustWrite(t, local, string(b))
	if got := findDotfilesPrograms(home); len(got) > 0 {
		t.Errorf("found %v", got)
	}
}

// mise's dotfiles goes from the global config, then its installs.
func TestRemoveMiseDotfiles(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script as mise")
	}
	home := t.TempDir()
	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	state := filepath.Join(dir, "state")
	mustWrite(t, state, "configured")
	script := `#!/bin/sh
echo "$*" >>` + log + `
s=$(cat ` + state + `)
entry() {
  case "$s" in
  configured) echo '[{"version":"0.1.32","installed":true,"active":true,"source":{"type":"mise.toml","path":"/h/.config/mise/config.toml"}}]' ;;
  installed) echo '[{"version":"0.1.32","installed":true,"active":false}]' ;;
  *) echo '[]' ;;
  esac
}
case "$*" in
"ls -J") printf '{"github:guettli/dotfiles":'; entry; echo '}' ;;
"ls github:guettli/dotfiles -J") entry ;;
"unuse -g github:guettli/dotfiles") echo installed >` + state + ` ;;
"uninstall --all github:guettli/dotfiles") echo gone >` + state + ` ;;
*) echo '[]' ;;
esac
`
	mustWrite(t, filepath.Join(dir, "mise"), script)
	if err := os.Chmod(filepath.Join(dir, "mise"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	tk := newTakeover(home, cacheDirFor(home), "apply")
	if !tk.active {
		t.Fatal("mise's dotfiles not found")
	}
	if err := tk.finish(); err != nil {
		t.Fatal(err)
	}
	calls := readFile(t, log)
	if !strings.Contains(calls, "unuse -g github:guettli/dotfiles\n") || !strings.Contains(calls, "uninstall --all github:guettli/dotfiles\n") {
		t.Errorf("mise calls:\n%s", calls)
	}
	if left := dotfilesLeftovers(home); len(left) > 0 {
		t.Errorf("left: %v", left)
	}
}

// A dotfiles repository of one's own in ~/.config/dotfiles is not
// guettli/dotfiles: apply and doctor leave it (and ~/.cache/dotfiles) alone.
func TestOwnDotfilesRepoIsLeftAlone(t *testing.T) {
	noMise(t)
	home := t.TempDir()
	dir := dotfilesConfigDir(home)
	mustWrite(t, filepath.Join(dir, ".git", "HEAD"), "ref: refs/heads/main\n")
	mustWrite(t, filepath.Join(dir, "README.md"), "# my dotfiles\n")
	mustWrite(t, filepath.Join(dir, "config.toml"), "[core]\neditor = \"vim\"\n")
	cache := filepath.Join(home, ".cache", "dotfiles", "x")
	mustWrite(t, cache, "mine\n")
	if left := dotfilesLeftovers(home); len(left) > 0 {
		t.Fatalf("leftovers: %v", left)
	}
	tk := newTakeover(home, cacheDirFor(home), "apply")
	if tk.active {
		t.Fatal("active")
	}
	if tk.importConfig() != nil || tk.takeFiles(nil) != nil || tk.finish() != nil {
		t.Fatal("did something")
	}
	for _, f := range []string{".git/HEAD", "README.md", "config.toml"} {
		if !exists(filepath.Join(dir, filepath.FromSlash(f))) {
			t.Errorf("%s is gone", f)
		}
	}
	if !exists(cache) {
		t.Error("~/.cache/dotfiles is gone")
	}
}

// With a real dotfiles install, only dotfiles' config leaves
// ~/.config/dotfiles; other files there stay.
func TestTakeoverMovesOnlyTheConfig(t *testing.T) {
	noMise(t)
	home := t.TempDir()
	dir := dotfilesConfigDir(home)
	mustWrite(t, filepath.Join(dir, "config.toml"), "shell = \"bash\"\n")
	mustWrite(t, filepath.Join(dir, "config.yaml"), "old: 1\n")
	mustWrite(t, filepath.Join(dir, "notes.txt"), "mine\n")
	tk := newTakeover(home, cacheDirFor(home), "apply")
	if !tk.active {
		t.Fatal("not active")
	}
	tk.importConfig()
	if err := tk.finish(); err != nil {
		t.Fatal(err)
	}
	if exists(filepath.Join(dir, "config.toml")) || !exists(filepath.Join(dir, "notes.txt")) || !exists(filepath.Join(dir, "config.yaml")) {
		t.Error("wrong files moved")
	}
}

// dotfiles ran again after a takeover (a timer): its backup holds
// shellenv's file, which must not become the user's original.
func TestTakeoverDropsShellenvBackup(t *testing.T) {
	noMise(t)
	home := t.TempDir()
	cacheDir := cacheDirFor(home)
	dotfilesHome(t, home, map[string]string{"templates/starship/starship.toml": "dotfiles\n"})
	starship := filepath.Join(home, ".config", "starship.toml")
	bak := backupPath(dotfilesCacheDir(home), starship)
	mustWrite(t, bak, managedHeader+"shellenv\n")
	tk := newTakeover(home, cacheDir, "apply")
	if err := tk.takeFiles(managedConfigs(home, UserConfig{})); err != nil {
		t.Fatal(err)
	}
	if exists(bak) || exists(backupPath(cacheDir, starship)) {
		t.Error("shellenv's file was kept as a backup")
	}
}

// A file dotfiles wrote and the user edited is saved aside, not adopted
// as the user's original (which uninstall would restore).
func TestEditedDotfilesFileNotAdopted(t *testing.T) {
	home := t.TempDir()
	cacheDir := cacheDirFor(home)
	c := Config{Source: starshipSource, Destination: filepath.Join(home, ".config", "starship.toml")}
	mustWrite(t, c.Destination, dotfilesManagedHeader+"\n# edited\n")
	if err := processConfig(c, TemplateData{Home: home}, cacheDir, "apply", false); err != nil {
		t.Fatal(err)
	}
	if exists(backupPath(cacheDir, c.Destination)) {
		t.Error("adopted as the user's original")
	}
	matches, _ := filepath.Glob(backupPath(cacheDir, c.Destination) + ".*")
	if len(matches) != 1 || !strings.Contains(readFile(t, matches[0]), "# edited") {
		t.Errorf("not saved aside: %v", matches)
	}
}

// A file that can't be taken over is not written by shellenv this time.
func TestTakeoverFailureSkipsFile(t *testing.T) {
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("needs a directory the user can't write")
	}
	noMise(t)
	home := t.TempDir()
	dotfilesHome(t, home, map[string]string{"templates/starship/starship.toml": "dotfiles\n"})
	cfgDir := filepath.Join(home, ".config")
	if err := os.Chmod(cfgDir, 0555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(cfgDir, 0755) })
	tk := newTakeover(home, cacheDirFor(home), "apply")
	if err := tk.takeFiles(managedConfigs(home, UserConfig{})); err == nil {
		t.Fatal("no error")
	}
	if !tk.skip[filepath.Join(cfgDir, "starship.toml")] {
		t.Error("not skipped")
	}
}

// Without git, the identity can't move to ~/.gitconfig: dotfiles' git
// config, which has it, stays and shellenv does not write its own.
func TestTakeoverKeepsGitConfigWithoutGit(t *testing.T) {
	noMise(t)
	t.Setenv("PATH", filepath.SplitList(os.Getenv("PATH"))[0])
	home := t.TempDir()
	gitCfg := dotfilesManagedHeader + "\n[user]\n    name = Git Name\n"
	dotfilesHome(t, home, map[string]string{"templates/git/config": gitCfg})
	tk := newTakeover(home, cacheDirFor(home), "apply")
	if err := tk.takeFiles(managedConfigs(home, UserConfig{})); err == nil {
		t.Fatal("no error")
	}
	dest := filepath.Join(home, ".config", "git", "config")
	if !tk.skip[dest] || readFile(t, dest) != gitCfg {
		t.Error("dotfiles' git config not kept")
	}
}

func TestHasManagedHeader(t *testing.T) {
	for _, tc := range []struct {
		body string
		want bool
	}{
		{managedHeader + "x\n", true},
		{"#!/bin/sh\n" + managedHeader + "x\n", true},
		{"#!/bin/sh", false},
		{"x\n" + managedHeader, false},
		{"#!/bin/sh\n" + dotfilesManagedHeader, false},
	} {
		if got := hasManagedHeader([]byte(tc.body), managedHeader); got != tc.want {
			t.Errorf("%q: %v", tc.body, got)
		}
	}
}

// Hooks have their header below the #! line. dotfiles' backup of
// shellenv's hook is dropped, not kept as the user's original.
func TestTakeoverDropsShellenvHookBackup(t *testing.T) {
	noMise(t)
	home := t.TempDir()
	cacheDir := cacheDirFor(home)
	key := "templates/git/hooks/pre-commit"
	dotfilesHome(t, home, map[string]string{key: "#!/bin/sh\n" + dotfilesManagedHeader + "dotfiles\n"})
	hook := dotfilesDest(home, key)
	ours, err := renderConfig(Config{Source: key}, TemplateData{Home: home})
	if err != nil || !strings.HasPrefix(string(ours), "#!") {
		t.Fatalf("shellenv's hook: %q, %v", ours, err)
	}
	bak := backupPath(dotfilesCacheDir(home), hook)
	mustWrite(t, bak, string(ours))
	tk := newTakeover(home, cacheDir, "apply")
	if err := tk.takeFiles(managedConfigs(home, UserConfig{})); err != nil {
		t.Fatal(err)
	}
	if exists(bak) || exists(backupPath(cacheDir, hook)) {
		t.Error("shellenv's hook was kept as a backup")
	}
}

// A dotfiles hook the user edited is saved aside, not adopted.
func TestEditedDotfilesHookNotAdopted(t *testing.T) {
	home := t.TempDir()
	cacheDir := cacheDirFor(home)
	c := Config{Source: "templates/git/hooks/pre-commit", Destination: filepath.Join(home, ".config", "git", "hooks", "pre-commit"), Mode: 0755}
	mustWrite(t, c.Destination, "#!/bin/sh\n"+dotfilesManagedHeader+"\n# edited\n")
	if err := processConfig(c, TemplateData{Home: home}, cacheDir, "apply", false); err != nil {
		t.Fatal(err)
	}
	if exists(backupPath(cacheDir, c.Destination)) {
		t.Error("adopted as the user's original")
	}
	matches, _ := filepath.Glob(backupPath(cacheDir, c.Destination) + ".*")
	if len(matches) != 1 || !strings.Contains(readFile(t, matches[0]), "# edited") {
		t.Errorf("not saved aside: %v", matches)
	}
}

// When mise can't list its tools, it is unknown whether mise installed
// dotfiles: no warning about a missing program.
func TestDotfilesProgramsUnknown(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script as mise")
	}
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "mise"), "#!/bin/sh\nexit 1\n")
	if err := os.Chmod(filepath.Join(dir, "mise"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	if _, ok := findDotfilesProgramsOK(t.TempDir()); ok {
		t.Error("ok although mise failed")
	}
	noMise(t)
	if _, ok := findDotfilesProgramsOK(t.TempDir()); !ok {
		t.Error("not ok although mise answered")
	}
}
