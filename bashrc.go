package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// ~/.bashrc belongs to the user. shellenv keeps its settings in its own file
// and adds one marked block to ~/.bashrc which loads it. Installers (conda,
// sdkman, nvm) may append to ~/.bashrc as they like.

const (
	shellenvBashrcSource = "templates/shellenv/bashrc"
	// legacyBashrcSource is the template older versions wrote to ~/.bashrc
	// itself. Its cache entry tells whether ~/.bashrc is still unchanged.
	legacyBashrcSource = "templates/bash/.bashrc"
	bashrcBlockStart   = "# >>> shellenv >>>"
	bashrcBlockEnd     = "# <<< shellenv <<<"
)

// skelBashrc is the distribution's default ~/.bashrc. A variable for tests.
var skelBashrc = "/etc/skel/.bashrc"

func shellenvBashrcPath(homeDir string) string {
	return filepath.Join(homeDir, ".config", "shellenv", "bashrc")
}

func bashrcBlock() string {
	return bashrcBlockStart + "\n" +
		"# Added by shellenv: https://github.com/guettli/shellenv\n" +
		`[ -f "$HOME/.config/shellenv/bashrc" ] && . "$HOME/.config/shellenv/bashrc"` + "\n" +
		bashrcBlockEnd + "\n"
}

func hasBashrcBlock(b []byte) bool {
	return bytes.Contains(b, []byte(bashrcBlockStart)) && bytes.Contains(b, []byte(bashrcBlockEnd))
}

// halfBlock: one marker is there, the other is gone. Edited by hand.
func halfBlock(b []byte) bool {
	return bytes.Contains(b, []byte(bashrcBlockStart)) != bytes.Contains(b, []byte(bashrcBlockEnd))
}

// isLegacyBashrc: ~/.bashrc was written by an older shellenv, which managed
// the whole file.
func isLegacyBashrc(b []byte) bool {
	return bytes.HasPrefix(b, []byte(managedHeader))
}

// ensureBashrc makes sure ~/.bashrc loads shellenv's bashrc. A ~/.bashrc
// written by an older shellenv or by dotfiles is replaced by the user's
// original (from the backup) or by the distribution's default.
func ensureBashrc(homeDir, cacheDir, command string) error {
	rc := filepath.Join(homeDir, ".bashrc")
	info, err := os.Lstat(rc)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	exists := err == nil
	if exists && info.Mode()&os.ModeSymlink != 0 {
		// A dotfiles manager (GNU stow) owns it: do not write through the link.
		if b, err := os.ReadFile(rc); err == nil && hasBashrcBlock(b) {
			return nil
		}
		fmt.Printf("⚠️  ~/.bashrc is a symlink. Add these lines to it yourself:\n%s", bashrcBlock())
		return nil
	}
	var current []byte
	mode := os.FileMode(0644)
	if exists {
		if current, err = os.ReadFile(rc); err != nil {
			return err
		}
		mode = info.Mode().Perm()
	}

	switch {
	case exists && isLegacyBashrc(current):
		return migrateLegacyBashrc(rc, current, legacyShellenvBashrc(rc, cacheDir), command)
	case exists && isDotfilesBashrc(current):
		return migrateLegacyBashrc(rc, current, dotfilesBashrc(homeDir, rc, cacheDir), command)
	case halfBlock(current):
		return fmt.Errorf("the shellenv block in %s is broken (one of the lines %q and %q is missing). Delete what is left of it, then run apply again", rc, bashrcBlockStart, bashrcBlockEnd)
	case hasBashrcBlock(current):
		fmt.Printf("   unchanged %s\n", rc)
		return nil
	case command != "apply":
		fmt.Printf("➕ would add the shellenv block to %s\n", rc)
		return nil
	}

	base := current
	if !exists {
		base = readSkel()
	}
	if err := writeFileAtomic(rc, withBlock(base), mode); err != nil {
		return err
	}
	fmt.Printf("✅ Added the shellenv block to %s\n", rc)
	return nil
}

// oldBashrc is a ~/.bashrc which a program managed as a whole: an older
// shellenv, or guettli/dotfiles.
type oldBashrc struct {
	by        string // "shellenv", "dotfiles"
	cacheFile string // the version the program wrote last
	original  string // the user's ~/.bashrc from before, in the program's backup
	saveTo    string // where a file edited by hand is saved
}

func legacyShellenvBashrc(rc, cacheDir string) oldBashrc {
	bak := backupPath(cacheDir, rc)
	return oldBashrc{
		by:        "shellenv",
		cacheFile: cacheFileFor(Config{Source: legacyBashrcSource, Destination: rc}, cacheDir),
		original:  bak,
		saveTo:    bak,
	}
}

// isManagedBashrc: a whole ~/.bashrc written by an older shellenv or by
// dotfiles. Never the user's own original.
func isManagedBashrc(b []byte) bool {
	return isLegacyBashrc(b) || isDotfilesBashrc(b)
}

func migrateLegacyBashrc(rc string, current []byte, old oldBashrc, command string) error {
	cached, _ := os.ReadFile(old.cacheFile)
	original, origErr := os.ReadFile(old.original)
	if origErr == nil && isManagedBashrc(original) {
		origErr = os.ErrNotExist // a backup of an old managed file: not the user's
	}

	// Lines an installer appended to the old file (what the old version moved
	// to ~/.bashrc.local) are kept. Other edits: save the old file.
	var tail []byte
	edited := !bytes.Equal(current, cached)
	if edited && len(cached) > 0 && bytes.HasPrefix(current, cached) {
		tail, edited = current[len(cached):], false
	}

	if command != "apply" {
		if origErr == nil {
			fmt.Printf("➕ would give you back your own %s (from %s), with the shellenv block on top\n", rc, tildePath(old.original))
		} else {
			fmt.Printf("➕ would replace %s (written by %s) by the default bashrc, with the shellenv block on top\n", rc, old.by)
		}
		return nil
	}

	if edited {
		saved := old.saveTo
		if _, err := os.Lstat(saved); err == nil {
			saved += "." + time.Now().Format("20060102-150405.000000000")
		}
		if err := os.MkdirAll(filepath.Dir(saved), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(saved, current, 0600); err != nil {
			return err
		}
		fmt.Printf("   Your edited %s was saved to %s. Copy what you need back into ~/.bashrc.\n", tildePath(rc), tildePath(saved))
	}
	base := readSkel()
	if origErr == nil {
		base = original
	}
	// The original may have the shellenv block already: only one.
	base, _ = cutBlock(base)
	if len(bytes.TrimSpace(tail)) > 0 {
		base = append([]byte{}, base...)
		if len(base) > 0 && base[len(base)-1] != '\n' {
			base = append(base, '\n')
		}
		base = append(base, tail...)
	}
	if err := writeFileAtomic(rc, withBlock(base), 0644); err != nil {
		return err
	}
	if origErr == nil {
		if err := os.Remove(old.original); err != nil {
			return err
		}
		fmt.Printf("✅ %s is yours again: your version from before %s is back, with the shellenv block on top\n", rc, old.by)
	} else {
		fmt.Printf("✅ %s is yours now: the default bashrc, with the shellenv block on top\n", rc)
	}
	fmt.Println("   Your lines below the block win over shellenv's settings.")
	if err := os.Remove(old.cacheFile); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func readSkel() []byte {
	b, err := os.ReadFile(skelBashrc)
	if err != nil {
		return nil
	}
	return b
}

// withBlock puts the block on top of base: then shellenv's PATH also reaches
// non-interactive shells (`ssh host cmd`; the default bashrc stops early
// there), and the user's own lines below win.
func withBlock(base []byte) []byte {
	out := []byte(bashrcBlock())
	if len(base) > 0 {
		out = append(out, '\n')
		out = append(out, base...)
		if !bytes.HasSuffix(out, []byte("\n")) {
			out = append(out, '\n')
		}
	}
	return out
}

// removeBashrcBlock is for uninstall: it removes the block from ~/.bashrc.
// A ~/.bashrc of an older shellenv is handled like any managed file.
func removeBashrcBlock(homeDir, cacheDir string) error {
	rc := filepath.Join(homeDir, ".bashrc")
	info, err := os.Lstat(rc)
	if os.IsNotExist(err) {
		return nil
	} else if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		fmt.Printf("   ~/.bashrc is a symlink: remove the shellenv block from it yourself\n")
		return nil
	}
	b, err := os.ReadFile(rc)
	if err != nil {
		return err
	}
	if isLegacyBashrc(b) {
		return uninstallFile(Config{Source: legacyBashrcSource, Destination: rc}, cacheDir)
	}
	out, ok := cutBlock(b)
	if !ok {
		if halfBlock(b) {
			fmt.Printf("   ~/.bashrc has a broken shellenv block: remove what is left of it yourself\n")
		}
		return nil
	}
	if err := writeFileAtomic(rc, out, info.Mode().Perm()); err != nil {
		return err
	}
	fmt.Printf("🗑  removed the shellenv block from %s\n", tildePath(rc))
	return nil
}

// cutBlock removes the shellenv block, and the empty line withBlock put
// after it.
func cutBlock(b []byte) ([]byte, bool) {
	return cutMarked(b, bashrcBlockStart, bashrcBlockEnd)
}

// cutMarked removes the lines from startMarker to endMarker, and up to two
// newlines after them.
func cutMarked(b []byte, startMarker, endMarker string) ([]byte, bool) {
	start := bytes.Index(b, []byte(startMarker))
	if start < 0 {
		return b, false
	}
	end := bytes.Index(b[start:], []byte(endMarker))
	if end < 0 {
		return b, false
	}
	end += start + len(endMarker)
	if end < len(b) && b[end] == '\n' {
		end++
	}
	if end < len(b) && b[end] == '\n' {
		end++
	}
	return append(append([]byte{}, b[:start]...), b[end:]...), true
}

// loginProfiles are the files a bash login shell reads (ssh, macOS Terminal,
// Git Bash and MSYS2 terminals). bash reads only the first one that exists.
var loginProfiles = []string{".bash_profile", ".bash_login", ".profile"}

// bashProfile is the ~/.bash_profile shellenv creates when none of
// loginProfiles exists: login shells then load ~/.bashrc, too.
const bashProfile = "# Created by shellenv. Login shells (ssh, macOS Terminal, Git Bash and\n" +
	"# MSYS2 terminals) read this file, not ~/.bashrc. Load ~/.bashrc, so they\n" +
	"# get the same setup.\n" +
	"# On macOS: Homebrew (it adds itself only to zsh's ~/.zprofile), and no\n" +
	"# \"default shell is now zsh\" message.\n" +
	"if [ -x /opt/homebrew/bin/brew ]; then eval \"$(/opt/homebrew/bin/brew shellenv)\"; fi\n" +
	"export BASH_SILENCE_DEPRECATION_WARNING=1\n" +
	"[ -f ~/.bashrc ] && . ~/.bashrc\n"

// bashProfileV1 is the ~/.bash_profile of versions before native Windows
// support. uninstall removes it, too.
const bashProfileV1 = "# Created by shellenv. Login shells (ssh, macOS Terminal) read this file,\n" +
	"# not ~/.bashrc. Load ~/.bashrc, so they get the same setup.\n" +
	"# On macOS: Homebrew (it adds itself only to zsh's ~/.zprofile), and no\n" +
	"# \"default shell is now zsh\" message.\n" +
	"if [ -x /opt/homebrew/bin/brew ]; then eval \"$(/opt/homebrew/bin/brew shellenv)\"; fi\n" +
	"export BASH_SILENCE_DEPRECATION_WARNING=1\n" +
	"[ -f ~/.bashrc ] && . ~/.bashrc\n"

// ensureBashProfile creates ~/.bash_profile if bash login shells would
// otherwise skip ~/.bashrc. An existing file is the user's: doctor checks it.
func ensureBashProfile(homeDir, command string) error {
	for _, name := range loginProfiles {
		if _, err := os.Lstat(filepath.Join(homeDir, name)); err == nil {
			return nil
		} else if !os.IsNotExist(err) {
			return err
		}
	}
	path := filepath.Join(homeDir, ".bash_profile")
	if command == "diff" {
		fmt.Printf("   would create %s (login shells load ~/.bashrc)\n", tildePath(path))
		return nil
	}
	if err := writeFileAtomic(path, []byte(bashProfile), 0644); err != nil {
		return err
	}
	fmt.Printf("✅ Created %s, so login shells load ~/.bashrc\n", tildePath(path))
	return nil
}

// removeBashProfile removes the ~/.bash_profile from ensureBashProfile, if
// it is unchanged.
func removeBashProfile(homeDir string) error {
	path := filepath.Join(homeDir, ".bash_profile")
	b, err := os.ReadFile(path)
	if err != nil || (string(b) != bashProfile && string(b) != bashProfileV1) {
		return nil
	}
	if err := os.Remove(path); err != nil {
		return err
	}
	fmt.Printf("🗑  removed %s\n", tildePath(path))
	return nil
}
