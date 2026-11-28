package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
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
	return bytes.Contains(b, []byte(bashrcBlockStart))
}

// isLegacyBashrc: ~/.bashrc was written by an older shellenv, which managed
// the whole file.
func isLegacyBashrc(b []byte) bool {
	return bytes.HasPrefix(b, []byte(managedHeader))
}

// ensureBashrc makes sure ~/.bashrc loads shellenv's bashrc. A ~/.bashrc
// written by an older shellenv is replaced by the user's original (from the
// backup) or by the distribution's default.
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
	if exists {
		if current, err = os.ReadFile(rc); err != nil {
			return err
		}
	}

	switch {
	case exists && isLegacyBashrc(current):
		return migrateLegacyBashrc(rc, current, cacheDir, command)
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
	if err := writeFileAtomic(rc, withBlock(base), 0644); err != nil {
		return err
	}
	fmt.Printf("✅ Added the shellenv block to %s\n", rc)
	return nil
}

func migrateLegacyBashrc(rc string, current []byte, cacheDir, command string) error {
	legacy := Config{Source: legacyBashrcSource, Destination: rc}
	cacheFile := cacheFileFor(legacy, cacheDir)
	cached, _ := os.ReadFile(cacheFile)
	edited := !bytes.Equal(current, cached)
	bak := backupPath(cacheDir, rc)
	original, origErr := os.ReadFile(bak)

	if command != "apply" {
		if origErr == nil {
			fmt.Printf("➕ would give you back your own %s (from %s), plus the shellenv block\n", rc, tildePath(bak))
		} else {
			fmt.Printf("➕ would replace %s by the default bashrc, plus the shellenv block\n", rc)
		}
		return nil
	}

	if edited {
		saved, err := backupFile(cacheDir, rc)
		if err != nil {
			return err
		}
		fmt.Printf("   Your edited %s was saved to %s. Copy what you need back into ~/.bashrc.\n", tildePath(rc), tildePath(saved))
	}
	base := readSkel()
	if origErr == nil {
		base = original
	}
	if err := writeFileAtomic(rc, withBlock(base), 0644); err != nil {
		return err
	}
	if origErr == nil {
		if err := os.Remove(bak); err != nil {
			return err
		}
		fmt.Printf("✅ %s is yours again: your old version is back, plus the shellenv block\n", rc)
	} else {
		fmt.Printf("✅ %s is yours now: the default bashrc, plus the shellenv block\n", rc)
	}
	if err := os.Remove(cacheFile); err != nil && !os.IsNotExist(err) {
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

func withBlock(base []byte) []byte {
	out := append([]byte{}, base...)
	if len(out) > 0 {
		if !bytes.HasSuffix(out, []byte("\n")) {
			out = append(out, '\n')
		}
		out = append(out, '\n')
	}
	return append(out, bashrcBlock()...)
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
		return nil
	}
	if err := writeFileAtomic(rc, out, info.Mode().Perm()); err != nil {
		return err
	}
	fmt.Printf("🗑  removed the shellenv block from %s\n", tildePath(rc))
	return nil
}

// cutBlock removes the shellenv block, and the empty line withBlock put in
// front of it.
func cutBlock(b []byte) ([]byte, bool) {
	start := bytes.Index(b, []byte(bashrcBlockStart))
	if start < 0 {
		return b, false
	}
	end := bytes.Index(b[start:], []byte(bashrcBlockEnd))
	if end < 0 {
		return b, false
	}
	end += start + len(bashrcBlockEnd)
	if end < len(b) && b[end] == '\n' {
		end++
	}
	head := b[:start]
	if bytes.HasSuffix(head, []byte("\n\n")) {
		head = head[:len(head)-1]
	}
	return append(append([]byte{}, head...), b[end:]...), true
}
