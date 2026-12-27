package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"text/template"
	"time"

	"github.com/BurntSushi/toml"
)

//go:embed all:templates/*
var templatesFS embed.FS

type Config struct {
	Source      string
	Destination string
	Mode        os.FileMode
	NoHeader    bool
	// NoAdopt: an existing file which shellenv did not write is an error
	// (not backed up and replaced), unless --force.
	NoAdopt bool
	// CacheKey names the cache baseline when several files share one Source.
	CacheKey string
	// EditHint is where the user should put their own changes instead
	// (~/.bashrc for shellenv's bashrc). The "local modification" error
	// names it.
	EditHint string
	// Data is the template data; nil means the default TemplateData.
	Data any
	// Extra is a profile file appended to Source before rendering.
	Extra string
	// Forget (dropped files only): another managed file has the same
	// destination now. Only the cache entry goes, the file stays.
	Forget bool
}

// TemplateData is what the templates can use.
type TemplateData struct {
	Home string
}

// runMise installs the tools declared in mise's config. On diff it only reports
// what is missing; on apply it runs `mise install` (idempotent).
func runMise(command, profile string) error {
	if _, err := exec.LookPath("mise"); err != nil {
		return fmt.Errorf("mise not found on PATH — install it first: https://mise.jdx.dev/getting-started.html")
	}
	if tools, err := baseMiseTools(); err == nil {
		if problem, fix := miseTooOld(tools); problem != "" {
			return fmt.Errorf("%s.\n   To fix it, run:\n      %s",
				problem, strings.ReplaceAll(fix, "\n", "\n      "))
		}
	}
	if command == "diff" {
		tools, err := miseTools(profile)
		if err != nil {
			return fmt.Errorf("could not read base tool list: %w", err)
		}
		// Check each base tool directly rather than via `mise ls --missing`, so
		// the answer is correct on a fresh machine (diff writes nothing, so the
		// conf.d file is not deployed yet) and is not polluted by the user's own
		// global/project mise config.
		var missing []string
		for _, tool := range tools {
			if !miseToolInstalled(tool) {
				missing = append(missing, tool.String())
			}
		}
		if len(missing) == 0 {
			fmt.Println("   All mise tools are already installed.")
			return nil
		}
		fmt.Println("\n--- mise tools to install (via `mise install`) ---")
		for _, tool := range missing {
			fmt.Printf("+ %s\n", tool)
		}
		fmt.Println()
		return nil
	}
	// command == "apply"
	fmt.Println("📦 Installing mise tools...")
	// This sometimes fails with "lockfile entry for <tool> ... locks https://github.com/...":
	// GitHub's release CDN answers with status 618 (jwt:expired) and mise up to
	// 2026.11.16 keeps that body as the download (jdx/mise#16284). Fixed in
	// jdx/mise#16283, so a newer mise fixes it; no retry here on purpose.
	cmd := exec.Command("mise", "install")
	// In the home directory: a project's mise.toml in the current directory
	// is not part of the base set.
	if home, err := os.UserHomeDir(); err == nil {
		cmd.Dir = home
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("mise install failed: %w", err)
	}
	fmt.Println("✅ mise tools installed!")
	pruneOldVersions(profile)
	return nil
}

// pruneOldVersions removes versions of the base tools which no config uses any
// more, so the weekly Renovate bumps don't pile up. `mise prune` keeps every
// version a tracked config (a project's mise.toml) still asks for. Failures
// only cost disk space, so they are reported, not fatal.
// retiredMiseTools were in the base set once. prune removes their old
// installs, too; mise keeps versions a project or `mise use -g` still asks for.
var retiredMiseTools = []string{
	"zoxide", "tealdeer", "bat",
	"atuin", // now github:atuinsh/atuin
}

func pruneOldVersions(profile string) {
	tools, err := miseTools(profile)
	if err != nil {
		return
	}
	args := []string{"prune", "--yes"}
	for _, t := range tools {
		args = append(args, t.Name)
	}
	args = append(args, retiredMiseTools...)
	cmd := exec.Command("mise", args...)
	if home, err := os.UserHomeDir(); err == nil {
		cmd.Dir = home
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		fmt.Printf("⚠️ mise prune failed (old tool versions stay installed): %v\n%s", err, out)
	}
}

// miseTool is a tool of the base set and its pinned version.
type miseTool struct {
	Name    string
	Version string
}

func (t miseTool) String() string { return t.Name + "@" + t.Version }

// baseMiseTools returns the tools declared in the embedded
// templates/mise/shellenv.toml [tools] table — the single source of truth for
// the base set, sorted by name for stable output. Tools limited to other
// operating systems (`os = [...]`) are left out, as mise does.
func baseMiseTools() ([]miseTool, error) {
	data, err := templatesFS.ReadFile("templates/mise/shellenv.toml")
	if err != nil {
		return nil, err
	}
	return parseMiseTools(data, miseOS(runtime.GOOS))
}

// miseTools are the base tools plus the tools of the profile.
func miseTools(profile string) ([]miseTool, error) {
	tools, err := baseMiseTools()
	if err != nil {
		return nil, err
	}
	data, err := templatesFS.ReadFile(profilesDir + "/" + profile + "/mise.toml")
	if profile == "" || err != nil {
		return tools, nil
	}
	more, err := parseMiseTools(data, miseOS(runtime.GOOS))
	if err != nil {
		return nil, err
	}
	return append(tools, more...), nil
}

// miseOS maps a GOOS to the name mise uses in a tool's `os` option.
func miseOS(goos string) string {
	if goos == "darwin" {
		return "macos"
	}
	return goos
}

// parseMiseTools reads a mise [tools] table whose values are a version string
// or a table like { version = "1.2.3", os = ["linux"] }, and keeps the tools
// mise installs on osName.
func parseMiseTools(data []byte, osName string) ([]miseTool, error) {
	var doc struct {
		Tools map[string]any `toml:"tools"`
	}
	if err := toml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	tools := make([]miseTool, 0, len(doc.Tools))
	for name, value := range doc.Tools {
		var version string
		switch v := value.(type) {
		case string:
			version = v
		case map[string]any:
			version, _ = v["version"].(string)
			if oses, ok := v["os"].([]any); ok && !slices.Contains(oses, any(osName)) {
				continue
			}
		}
		if version == "" {
			return nil, fmt.Errorf("tool %s: no version", name)
		}
		tools = append(tools, miseTool{Name: name, Version: version})
	}
	sort.Slice(tools, func(i, j int) bool { return tools[i].Name < tools[j].Name })
	return tools, nil
}

// miseToolInstalled reports whether the tool is installed in the version
// mise uses for it. That is the pinned version, unless the user's own mise
// config (`mise use -g`) asks for another one: then that is the user's choice
// and only has to be installed. mise runs in the home directory, so a project's
// mise.toml in the current directory does not count.
func miseToolInstalled(tool miseTool) bool {
	home, err := os.UserHomeDir()
	if err != nil {
		return false
	}
	cmd := exec.Command("mise", "ls", tool.Name, "-J")
	cmd.Dir = home
	out, err := cmd.Output()
	if err != nil {
		return false
	}
	var entries []miseLsEntry
	if err := json.Unmarshal(out, &entries); err != nil {
		return false
	}
	return toolInstalled(entries, tool, miseConfigPath(home))
}

// miseConfigPath is shellenv's own mise config.
func miseConfigPath(homeDir string) string {
	return filepath.Join(homeDir, ".config", "mise", "conf.d", "shellenv.toml")
}

// miseLsEntry is one entry of `mise ls <tool> -J`.
type miseLsEntry struct {
	Version   string `json:"version"`
	Installed bool   `json:"installed"`
	Active    bool   `json:"active"`
	Source    struct {
		Path string `json:"path"`
	} `json:"source"`
}

// isOurs reports whether path is ours, shellenv's mise config. On Windows
// mise may write it with other slashes or case.
func isOurs(path, ours string) bool {
	return filepath.Clean(path) == ours || (runtime.GOOS == "windows" && samePath(path, ours))
}

// toolInstalled is miseToolInstalled for the parsed `mise ls` output.
func toolInstalled(entries []miseLsEntry, tool miseTool, ours string) bool {
	for _, e := range entries {
		if e.Active && e.Source.Path != "" && !isOurs(e.Source.Path, ours) {
			return e.Installed
		}
	}
	for _, e := range entries {
		if e.Installed && (tool.Version == "latest" || e.Version == tool.Version) {
			return true
		}
	}
	return false
}

const managedHeader = "# DO NOT EDIT\n" +
	"# Managed by shellenv: https://github.com/guettli/shellenv\n\n"

// hasManagedHeader reports whether b starts with header, below a shebang
// line if it has one (see addManagedHeader).
func hasManagedHeader(b []byte, header string) bool {
	if bytes.HasPrefix(b, []byte("#!")) {
		end := bytes.IndexByte(b, '\n')
		if end < 0 {
			return false
		}
		b = b[end+1:]
	}
	return bytes.HasPrefix(b, []byte(header))
}

// addManagedHeader puts the "do not edit" comment at the top of the file, but
// below a shebang line. A shebang only counts if it is the very first line, so
// nothing may go above it.
func addManagedHeader(content []byte) []byte {
	shebang := []byte(nil)
	body := content
	if bytes.HasPrefix(content, []byte("#!")) {
		end := bytes.IndexByte(content, '\n')
		if end < 0 {
			// A shebang without a trailing newline. Add one, so the header does
			// not end up on the same line.
			shebang, body = append(content[:len(content):len(content)], '\n'), nil
		} else {
			shebang, body = content[:end+1], content[end+1:]
		}
	}

	out := make([]byte, 0, len(shebang)+len(managedHeader)+len(body))
	out = append(out, shebang...)
	out = append(out, managedHeader...)
	out = append(out, body...)
	return out
}

// renderConfig renders config.Source with data and adds
// the managed header.
func renderConfig(config Config, data any) ([]byte, error) {
	contentBytes, err := templatesFS.ReadFile(config.Source)
	if err != nil {
		return nil, fmt.Errorf("failed to read embedded file: %w", err)
	}
	if config.Extra != "" {
		extra, err := templatesFS.ReadFile(config.Extra)
		if err != nil {
			return nil, fmt.Errorf("failed to read embedded file: %w", err)
		}
		contentBytes = append(append(contentBytes, '\n'), extra...)
	}

	tmpl, err := template.New(filepath.Base(config.Source)).Parse(string(contentBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to parse template: %w", err)
	}

	var renderedBuffer bytes.Buffer
	if err := tmpl.Execute(&renderedBuffer, data); err != nil {
		return nil, fmt.Errorf("failed to execute template: %w", err)
	}
	renderedContent := renderedBuffer.Bytes()
	if !config.NoHeader {
		renderedContent = addManagedHeader(renderedContent)
	}
	return renderedContent, nil
}

func cacheFileFor(config Config, cacheDir string) string {
	if config.CacheKey != "" {
		return filepath.Join(cacheDir, config.CacheKey)
	}
	return filepath.Join(cacheDir, config.Source)
}

func processConfig(config Config, data any, cacheDir string, command string, force bool) error {
	if config.Data != nil {
		data = config.Data
	}
	// 1. Render the template
	renderedContent, err := renderConfig(config, data)
	if err != nil {
		return err
	}

	cacheFile := cacheFileFor(config, cacheDir)

	if command == "diff" {
		return runDiffCommand(config.Destination, renderedContent, "Current File", "Template Render")
	}

	// command == "apply"

	// Ensure destination directory exists
	destDir := filepath.Dir(config.Destination)
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", destDir, err)
	}
	// Create cache dir structure
	if err := os.MkdirAll(filepath.Dir(cacheFile), 0755); err != nil {
		return fmt.Errorf("failed to create cache directory: %w", err)
	}

	newFile := config.Destination + ".new"

	// 2. Check for local modifications if destination exists
	if fileInfo, err := os.Lstat(config.Destination); err == nil {
		if fileInfo.Mode()&os.ModeSymlink != 0 {
			// A symlink (GNU stow, a dotfiles manager). Writing would change
			// the link target; move the link itself to the backup instead.
			if _, err := backupFile(cacheDir, config.Destination); err != nil {
				return err
			}
		} else if destBytes, err := os.ReadFile(config.Destination); err == nil && !bytes.Equal(destBytes, renderedContent) {
			// Destination differs from what we'd write. Only a problem if it also
			// diverges from the last applied baseline — otherwise it's just a
			// normal template update (or the cache is stale) and is safe to overwrite.
			if cacheBytes, err := os.ReadFile(cacheFile); err == nil {
				if !bytes.Equal(cacheBytes, destBytes) {
					if err := handleLocalModification(config, cacheDir, renderedContent, newFile, force); err != nil {
						return err
					}
				}
			} else if os.IsNotExist(err) {
				// Destination exists but no cache: a file shellenv did not write.
				if hasManagedHeader(destBytes, dotfilesManagedHeader) {
					// dotfiles wrote it and it was edited (unchanged ones are
					// gone already). Not the user's original: kept aside.
					saved, err := saveAside(cacheDir, config.Destination)
					if err != nil {
						return err
					}
					fmt.Printf("   %s was written by dotfiles and edited by hand. It was saved to %s: copy what you still need from it\n",
						tildePath(config.Destination), tildePath(saved))
				} else {
					if config.NoAdopt && !force {
						return fmt.Errorf("%s exists and was not written by shellenv. Move its settings to %s and delete it (or use --force to back it up and replace it)",
							config.Destination, adoptHint(config))
					}
					if _, err := backupFile(cacheDir, config.Destination); err != nil {
						return err
					}
				}
			} else {
				return fmt.Errorf("read cache %s: %w", cacheFile, err)
			}
		}
	}

	mode := config.Mode
	if mode == 0 {
		mode = 0644
	}

	// 3. Write destination file (skip if already up to date)
	if destBytes, err := os.ReadFile(config.Destination); err == nil && bytes.Equal(destBytes, renderedContent) {
		fmt.Printf("   unchanged %s\n", config.Destination)
		os.Remove(newFile)
		// Repair the mode, for example a hook that lost its execute bit.
		// Windows has no execute bit: git runs hooks by their #! line.
		if info, err := os.Lstat(config.Destination); err == nil && runtime.GOOS != "windows" && config.Mode != 0 && info.Mode().IsRegular() && info.Mode().Perm() != mode.Perm() {
			if err := os.Chmod(config.Destination, mode.Perm()); err != nil {
				return fmt.Errorf("failed to set mode of %s: %w", config.Destination, err)
			}
			fmt.Printf("   fixed mode of %s\n", config.Destination)
		}
		// The destination already matches; make sure the cache baseline agrees too,
		// so a stale cache doesn't cause a false "local modification" next time.
		if err := os.WriteFile(cacheFile, renderedContent, 0644); err != nil {
			return fmt.Errorf("failed to update cache: %w", err)
		}
		return nil
	}

	if err := writeFileAtomic(config.Destination, renderedContent, mode); err != nil {
		return fmt.Errorf("failed to write destination file: %w", err)
	}
	os.Remove(newFile)

	// 4. Update cache baseline
	err = os.WriteFile(cacheFile, renderedContent, 0644)
	if err != nil {
		return fmt.Errorf("failed to update cache: %w", err)
	}

	fmt.Printf("✅ Applied %s\n", config.Destination)
	return nil
}

// handleLocalModification deals with a destination which differs from what
// shellenv wrote last time. That is an error, unless force: then the edited
// file is backed up and replaced.
func handleLocalModification(config Config, cacheDir string, renderedContent []byte, newFile string, force bool) error {
	fmt.Printf("\n⚠️ LOCAL MODIFICATION DETECTED: %s\n", config.Destination)
	if err := os.WriteFile(newFile, renderedContent, 0644); err != nil {
		return fmt.Errorf("failed to write %s for diffing: %w", newFile, err)
	}
	fmt.Printf("   To see diff execute:\n   diff %s %s\n", config.Destination, newFile)
	if !force {
		where := "the shellenv templates"
		if config.EditHint != "" {
			where = config.EditHint
		}
		return fmt.Errorf("local modifications detected in %s. Move your changes to %s, or use --force to back up your version and overwrite it", config.Destination, where)
	}
	bak, err := backupFile(cacheDir, config.Destination)
	if err != nil {
		return err
	}
	fmt.Printf("   Continuing anyway because --force was used. Your version was saved to %s\n", bak)
	return nil
}

// backupRoot is where shellenv keeps copies of files it replaced.
func backupRoot(cacheDir string) string {
	return filepath.Join(filepath.Dir(cacheDir), "backup")
}

// backupPath is the backup location of the first version of path that
// shellenv replaced (the one `shellenv uninstall` restores).
//
// The absolute path is mirrored below the backup directory. On Windows its
// volume ("C:", `\\server\share`) becomes a plain directory ("C",
// `server\share`): a colon inside a path is invalid there.
func backupPath(cacheDir, path string) string {
	vol := filepath.VolumeName(path)
	return filepath.Join(backupRoot(cacheDir), volumeDir(vol), path[len(vol):])
}

// volumeDir turns a Windows volume name into a relative directory name.
// It is "" for the empty volume of Unix paths.
func volumeDir(vol string) string {
	return strings.Trim(strings.NewReplacer(":", "", "?", "").Replace(vol), `\/.`)
}

// backupFile moves path below the backup directory, mirroring its absolute
// path. The first backup of a path keeps the plain name (uninstall restores
// it); later ones get a timestamp suffix. Symlinks are moved as links.
func backupFile(cacheDir, path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	dst := backupPath(cacheDir, abs)
	if _, err := os.Lstat(dst); err == nil {
		dst += "." + time.Now().Format("20060102-150405.000000000")
	} else if !os.IsNotExist(err) {
		return "", err
	}
	if err := moveFile(abs, dst); err != nil {
		return "", fmt.Errorf("back up %s: %w", abs, err)
	}
	fmt.Printf("   Backed up %s to %s\n", tildePath(abs), tildePath(dst))
	return dst, nil
}

// moveFile renames src to dst, creating dst's directory. Across file
// systems it copies, then removes src. Symlinks are moved as links.
func moveFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	err := os.Rename(src, dst)
	if err == nil {
		return nil
	}
	info, lerr := os.Lstat(src)
	if lerr != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		target, err := os.Readlink(src)
		if err != nil {
			return err
		}
		if err := os.Symlink(target, dst); err != nil {
			return err
		}
	} else {
		b, err := os.ReadFile(src)
		if err != nil {
			return err
		}
		if err := os.WriteFile(dst, b, info.Mode().Perm()); err != nil {
			return err
		}
	}
	return os.Remove(src)
}

// saveAside moves path to a time-stamped name below the backup directory:
// kept, but not one `shellenv uninstall` restores as the user's original.
func saveAside(cacheDir, path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	dst := backupPath(cacheDir, abs) + "." + time.Now().Format("20060102-150405.000000000")
	return dst, moveFile(abs, dst)
}

func runDiffCommand(destPath string, compareContent []byte, labelA string, labelB string) error {
	// Create a temporary file for the compareContent
	tmpFile, err := os.CreateTemp("", "shellenv-compare-*")
	if err != nil {
		return fmt.Errorf("failed to create temp file for diff: %w", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.Write(compareContent); err != nil {
		return fmt.Errorf("failed to write to temp file: %w", err)
	}
	tmpFile.Close()

	if _, err := os.Stat(destPath); os.IsNotExist(err) {
		fmt.Printf("   File %s does not exist yet. It will be created.\n", destPath)
		return nil
	}

	if current, err := os.ReadFile(destPath); err == nil && bytes.Equal(current, compareContent) {
		fmt.Printf("   %s is up to date.\n", destPath)
		return nil
	}
	if _, err := exec.LookPath("diff"); err != nil {
		return fmt.Errorf("the diff command is missing. Install it: %s", installHint("diffutils"))
	}
	cmd := exec.Command("diff", "-u", "--label", labelA, "--label", labelB, destPath, tmpFile.Name())

	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = os.Stderr

	err = cmd.Run()
	if err != nil {
		// diff exits with 1 if there are differences
		if exitError, ok := err.(*exec.ExitError); ok && exitError.ExitCode() == 1 {
			fmt.Printf("\n--- Diff for %s ---\n", destPath)
			fmt.Println(out.String())
			return nil
		}
		return fmt.Errorf("diff command failed: %w", err)
	}

	fmt.Printf("   %s is up to date.\n", destPath)
	return nil
}

// loginShell returns the user's login shell from the passwd database (macOS:
// Directory Services), falling back to $SHELL.
func loginShell() string {
	u := os.Getenv("USER")
	if cur, err := user.Current(); err == nil {
		u = cur.Username
	}
	if u != "" {
		if out, err := exec.Command("getent", "passwd", u).Output(); err == nil {
			fields := strings.Split(strings.TrimSpace(string(out)), ":")
			if len(fields) >= 7 && fields[6] != "" {
				return fields[6]
			}
		}
	}
	if runtime.GOOS == "darwin" && u != "" {
		// macOS has no getent; Directory Services knows the login shell.
		if out, err := exec.Command("dscl", ".", "-read", "/Users/"+u, "UserShell").Output(); err == nil {
			if f := strings.Fields(string(out)); len(f) == 2 && f[0] == "UserShell:" {
				return f[1]
			}
		}
	}
	return os.Getenv("SHELL")
}
