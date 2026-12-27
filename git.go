package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// gitConfigSource is the template deployed to ~/.config/git/config.
const gitConfigSource = "templates/git/config"

// userGitconfigHeader starts the ~/.gitconfig which shellenv creates for the
// user. The file must exist: `git config --global` writes to
// ~/.config/git/config when ~/.gitconfig is missing, which would modify the
// managed file.
const userGitconfigHeader = "# Your own git settings. Not managed by shellenv: it manages\n" +
	"# ~/.config/git/config, which git reads first; settings here win.\n"

// ensureUserGitconfig creates ~/.gitconfig with a short header if it is
// missing.
func ensureUserGitconfig(path, command string) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	if command == "diff" {
		fmt.Printf("   would create %s (your own git settings)\n", path)
		return nil
	}
	if err := writeFileAtomic(path, []byte(userGitconfigHeader), 0644); err != nil {
		return err
	}
	fmt.Printf("✅ Created %s for your own git settings\n", path)
	return nil
}

// gitGlobal returns a value of the user's global git config, or "".
func gitGlobal(key string) string {
	out, err := exec.Command("git", "config", "--global", key).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// identityFix is the command which sets the missing git identity.
const identityFix = `git config --global user.name "Your Name"
git config --global user.email you@example.com`

// ensureGitIdentity asks for user.name and user.email if the global git
// config has none, and stores the answers with `git config --global` (in
// ~/.gitconfig, which belongs to the user). Without a terminal it only warns.
// planned are the keys the dotfiles takeover sets (diff: would set).
func ensureGitIdentity(in io.Reader, out io.Writer, interactive bool, command string, planned ...map[string]bool) error {
	if _, err := exec.LookPath("git"); err != nil {
		return nil // install.sh needs git; doctor reports a missing one
	}
	r := bufio.NewReader(in)
	for _, item := range []struct{ key, question string }{
		{"user.name", "Your full name (for git commits)"},
		{"user.email", "Your email (for git commits)"},
	} {
		if gitGlobal(item.key) != "" || (len(planned) > 0 && planned[0][item.key]) {
			continue
		}
		if command == "diff" {
			fmt.Fprintf(out, "   git %s is not set: apply will ask for it\n", item.key)
			continue
		}
		if !interactive {
			fmt.Fprintf(out, "⚠️ git %s is not set. Set it with:\n   %s\n", item.key,
				strings.ReplaceAll(identityFix, "\n", "\n   "))
			continue
		}
		answer, err := prompt(r, out, item.question, "")
		if err != nil {
			return err
		}
		if answer == "" {
			fmt.Fprintf(out, "⚠️ Skipped. Set it later with: git config --global %s ...\n", item.key)
			continue
		}
		if b, err := exec.Command("git", "config", "--global", item.key, answer).CombinedOutput(); err != nil {
			return fmt.Errorf("git config --global %s: %v: %s", item.key, err, strings.TrimSpace(string(b)))
		}
		fmt.Fprintf(out, "✅ Set git %s\n", item.key)
	}
	return nil
}

// checkXDGConfigHome: git reads $XDG_CONFIG_HOME/git/config, shellenv
// writes ~/.config/git/config. If they differ, git would silently not see
// the managed settings (hooks).
func checkXDGConfigHome(homeDir string) error {
	x := os.Getenv("XDG_CONFIG_HOME")
	want := filepath.Join(homeDir, ".config")
	if x == "" || filepath.Clean(x) == want || (runtime.GOOS == "windows" && samePath(x, want)) {
		return nil
	}
	return fmt.Errorf("XDG_CONFIG_HOME is %s: git would read $XDG_CONFIG_HOME/git/config, but shellenv writes ~/.config/git/config. "+
		"Unset XDG_CONFIG_HOME or set it to ~/.config; the git config was not deployed", x)
}

// adoptHint names where the settings of an unadoptable file should go.
func adoptHint(c Config) string {
	if c.Source == gitConfigSource {
		return "~/.gitconfig"
	}
	if c.CacheKey != "" {
		return "the repository's .git/hooks (shellenv's hook runs it there)"
	}
	return "the shellenv templates"
}

// writeFileAtomic writes via a temp file in the same directory and a
// rename, so a crash never leaves a truncated file.
func writeFileAtomic(path string, data []byte, mode os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name) // no-op after a successful rename
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(name, mode); err != nil {
		return err
	}
	return os.Rename(name, path)
}

// gitVersion returns the version of git, like "2.43.0", or "".
func gitVersion() string {
	out, err := exec.Command("git", "version").Output()
	if err != nil {
		return ""
	}
	// "git version 2.43.0", "git version 2.47.1.windows.1"
	return strings.TrimPrefix(strings.TrimSpace(string(out)), "git version ")
}

// gitAtLeast reports whether version is at least major.minor.
func gitAtLeast(version string, major, minor int) bool {
	var ma, mi int
	if _, err := fmt.Sscanf(version, "%d.%d", &ma, &mi); err != nil {
		return false
	}
	return ma > major || ma == major && mi >= minor
}
