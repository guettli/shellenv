package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBackupPathWindowsDrive(t *testing.T) {
	got := backupPath(`C:\Users\me\.local\state\shellenv\installed_cache`, `C:\Users\me\.config\starship.toml`)
	if want := `C:\Users\me\.local\state\shellenv\backup\C\Users\me\.config\starship.toml`; got != want {
		t.Errorf("backupPath = %q, want %q", got, want)
	}
}

// A file shellenv did not write is backed up below the drive's directory,
// and uninstall puts it back.
func TestBackupFileWindows(t *testing.T) {
	home := t.TempDir()
	cacheDir := cacheDirFor(home)
	path := filepath.Join(home, ".config", "starship.toml")
	mustWrite(t, path, "# mine\n")
	bak, err := backupFile(cacheDir, path)
	if err != nil {
		t.Fatal(err)
	}
	if readFile(t, bak) != "# mine\n" || bak != backupPath(cacheDir, path) {
		t.Errorf("backup at %s", bak)
	}
	if err := uninstallFile(Config{Source: "templates/starship/starship.toml", Destination: path}, cacheDir); err != nil {
		t.Fatal(err)
	}
	if readFile(t, path) != "# mine\n" {
		t.Error("not restored")
	}
}

func TestMisesOnPathWindows(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "mise.exe"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	got := misesOnPath()
	if len(got) != 1 || got[0].path != filepath.Join(dir, "mise.exe") {
		t.Errorf("misesOnPath() = %v", got)
	}
}
