package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func readFile(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// gitHome makes home the HOME of git commands run by the code under test.
func gitHome(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("GIT_CONFIG_GLOBAL", "")
	os.Unsetenv("GIT_CONFIG_GLOBAL")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	return home
}

func TestCheckXDGConfigHome(t *testing.T) {
	home := t.TempDir()
	for _, tc := range []struct {
		val     string
		wantErr bool
	}{{"", false}, {filepath.Join(home, ".config"), false}, {filepath.Join(home, ".config") + "/", false}, {"/elsewhere", true}} {
		t.Setenv("XDG_CONFIG_HOME", tc.val)
		if err := checkXDGConfigHome(home); (err != nil) != tc.wantErr {
			t.Errorf("XDG_CONFIG_HOME=%q: err = %v", tc.val, err)
		}
	}
}

func gitConfigEntry(home string) Config {
	return Config{Source: gitConfigSource, Destination: filepath.Join(home, ".config", "git", "config"), NoAdopt: true}
}

func TestUnmanagedXDGGitConfigIsAnError(t *testing.T) {
	home := t.TempDir()
	cacheDir := filepath.Join(home, "cache")
	dest := filepath.Join(home, ".config", "git", "config")
	mustWrite(t, dest, "[core]\n    editor = vim\n")
	data := TemplateData{Home: home}
	err := processConfig(gitConfigEntry(home), data, cacheDir, "apply", false)
	if err == nil || !strings.Contains(err.Error(), "~/.gitconfig") {
		t.Fatalf("want error pointing to ~/.gitconfig, got %v", err)
	}
	if !strings.Contains(readFile(t, dest), "editor = vim") {
		t.Error("user's file changed")
	}
	// --force backs it up and deploys.
	if err := processConfig(gitConfigEntry(home), data, cacheDir, "apply", true); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(readFile(t, backupPath(cacheDir, dest)), "editor = vim") || !strings.Contains(readFile(t, dest), "hooksPath") {
		t.Error("force did not back up and deploy")
	}
}

func TestEnsureUserGitconfig(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, ".gitconfig")
	if err := ensureUserGitconfig(path, "diff"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("diff created ~/.gitconfig")
	}
	if err := ensureUserGitconfig(path, "apply"); err != nil {
		t.Fatal(err)
	}
	if readFile(t, path) != userGitconfigHeader {
		t.Error("unexpected content")
	}
	mustWrite(t, path, "[user]\n    name = Jane\n")
	if err := ensureUserGitconfig(path, "apply"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(readFile(t, path), "Jane") {
		t.Error("existing ~/.gitconfig was overwritten")
	}
}

// The identity goes to ~/.gitconfig (the user's file), never into the
// managed ~/.config/git/config.
func TestEnsureGitIdentityAsks(t *testing.T) {
	home := gitHome(t)
	mustWrite(t, filepath.Join(home, ".config", "git", "config"), "[core]\n    hooksPath = x\n")
	if err := ensureUserGitconfig(filepath.Join(home, ".gitconfig"), "apply"); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := ensureGitIdentity(strings.NewReader("Jane Doe\njane@example.com\n"), &out, true, "apply"); err != nil {
		t.Fatal(err)
	}
	got := readFile(t, filepath.Join(home, ".gitconfig"))
	if !strings.Contains(got, "Jane Doe") || !strings.Contains(got, "jane@example.com") {
		t.Errorf("~/.gitconfig = %q", got)
	}
	if strings.Contains(readFile(t, filepath.Join(home, ".config", "git", "config")), "Jane") {
		t.Error("identity written into the managed file")
	}

	// Set already: no questions.
	out.Reset()
	if err := ensureGitIdentity(strings.NewReader(""), &out, true, "apply"); err != nil {
		t.Fatal(err)
	}
	if out.Len() != 0 {
		t.Errorf("asked again: %q", out.String())
	}
}

func TestEnsureGitIdentityNonInteractiveWarns(t *testing.T) {
	home := gitHome(t)
	var out bytes.Buffer
	if err := ensureGitIdentity(strings.NewReader(""), &out, false, "apply"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "git config --global user.name") {
		t.Errorf("no hint: %q", out.String())
	}
	if _, err := os.Stat(filepath.Join(home, ".gitconfig")); !os.IsNotExist(err) {
		t.Error("wrote ~/.gitconfig without a terminal")
	}
}
