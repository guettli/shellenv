package main

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// Tests of the code paths for Windows (and the other systems) which run
// everywhere.

func TestVolumeDir(t *testing.T) {
	for vol, want := range map[string]string{
		"":               "",
		"C:":             "C",
		`\\server\share`: `server\share`,
		`\\?\C:`:         "C",
		"//server/share": "server/share",
	} {
		if got := volumeDir(vol); got != want {
			t.Errorf("volumeDir(%q) = %q, want %q", vol, got, want)
		}
	}
}

func TestBackupPathUnixUnchanged(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix paths")
	}
	got := backupPath("/s/shellenv/installed_cache", "/home/me/.bashrc")
	if want := "/s/shellenv/backup/home/me/.bashrc"; got != want {
		t.Errorf("backupPath = %q, want %q", got, want)
	}
}

func TestWindowsMiseUpdateHint(t *testing.T) {
	for real, want := range map[string]string{
		`C:\Users\me\AppData\Local\Microsoft\WinGet\Packages\jdx.mise_Microsoft.Winget.Source_8wekyb3d8bbwe\mise\bin\mise.exe`: "winget upgrade jdx.mise",
		`C:\Users\me\scoop\apps\mise\current\bin\mise.exe`:                                                                     "scoop update mise",
		`C:\ProgramData\chocolatey\bin\mise.exe`:                                                                               "choco upgrade mise",
		`C:\ProgramData\scoop\shims\mise.exe`:                                                                                  "scoop update -g mise",
		`C:\msys64\home\me\.local\bin\mise.exe`:                                                                                "mise self-update",
		`C:\Users\me\.local\bin\mise.exe`:                                                                                      "mise self-update",
	} {
		if got := windowsMiseUpdateHint(real); got != want {
			t.Errorf("windowsMiseUpdateHint(%q) = %q, want %q", real, got, want)
		}
	}
}

func TestSamePathWindows(t *testing.T) {
	if !samePath(`C:\Users\Me`, `c:/users/me/`) {
		t.Error("same path not recognized")
	}
	if samePath(`C:\msys64\home\me`, `C:\Users\me`) {
		t.Error("different paths are the same")
	}
}

func TestToolInstalled(t *testing.T) {
	ours := miseConfigPath("/home/me")
	entry := func(version string, installed, active bool, src string) miseLsEntry {
		e := miseLsEntry{Version: version, Installed: installed, Active: active}
		e.Source.Path = src
		return e
	}
	tool := miseTool{Name: "starship", Version: "1.2.3"}
	cases := []struct {
		name    string
		entries []miseLsEntry
		want    bool
	}{
		{"pinned version installed", []miseLsEntry{entry("1.2.3", true, true, ours)}, true},
		{"only an older version", []miseLsEntry{entry("1.2.2", true, true, ours)}, false},
		// Our config is active, but the pinned version is missing: not
		// mistaken for the user's own choice.
		{"pinned version missing", []miseLsEntry{entry("1.2.3", false, true, ours), entry("1.2.2", true, false, "")}, false},
		{"user's own version installed", []miseLsEntry{entry("1.0.0", true, true, "/home/me/.config/mise/config.toml")}, true},
		{"user's own version missing", []miseLsEntry{entry("1.0.0", false, true, "/home/me/.config/mise/config.toml"), entry("1.2.3", true, false, "")}, false},
	}
	for _, c := range cases {
		if got := toolInstalled(c.entries, tool, ours); got != c.want {
			t.Errorf("%s: toolInstalled = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestToolInstalledWindowsPath(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows paths")
	}
	ours := `C:\Users\Me\.config\mise\conf.d\shellenv.toml`
	e := miseLsEntry{Version: "1.2.3", Installed: false, Active: true}
	e.Source.Path = `c:/users/me/.config/mise/conf.d/shellenv.toml`
	// Our config, written differently: the pinned version is missing.
	if toolInstalled([]miseLsEntry{e}, miseTool{Name: "starship", Version: "1.2.3"}, ours) {
		t.Error("our own config not recognized")
	}
}

// No tmux on Windows, so no ~/.tmux.conf either. One an older version wrote
// there is removed like a retired file.
func TestTmuxConfWindows(t *testing.T) {
	isTmux := func(c Config) bool { return strings.HasSuffix(c.Destination, ".tmux.conf") }
	managed := slices.ContainsFunc(managedConfigs("/home/me", UserConfig{}), isTmux)
	retired := slices.ContainsFunc(retiredConfigs("/home/me"), isTmux)
	windows := runtime.GOOS == "windows"
	if managed == windows || retired != windows {
		t.Errorf("~/.tmux.conf managed = %v, retired = %v on %s", managed, retired, runtime.GOOS)
	}
}

// uninstall removes the ~/.bash_profile of older versions, too, but not an
// edited one.
func TestRemoveBashProfileV1(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, ".bash_profile")
	mustWrite(t, path, bashProfileV1)
	if err := removeBashProfile(home); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("unchanged old ~/.bash_profile not removed")
	}
	edited := bashProfile + "export EDITOR=micro\n"
	mustWrite(t, path, edited)
	if err := removeBashProfile(home); err != nil {
		t.Fatal(err)
	}
	if readFile(t, path) != edited {
		t.Error("edited ~/.bash_profile not kept")
	}
}

func TestWrongWindowsHome(t *testing.T) {
	if runtime.GOOS != "windows" {
		if wrongWindowsHome("/somewhere/else") != "" {
			t.Error("only on Windows")
		}
		return
	}
	t.Setenv("HOME", `C:\msys64\home\me`)
	if got := wrongWindowsHome(`C:\Users\me`); got != `C:\msys64\home\me` {
		t.Errorf("wrongWindowsHome = %q", got)
	}
	t.Setenv("HOME", `c:/users/me`)
	if got := wrongWindowsHome(`C:\Users\me`); got != "" {
		t.Errorf("same home reported: %q", got)
	}
}

// doctor on Windows gives no Unix-only advice.
func TestInstallHintWindows(t *testing.T) {
	for _, pkg := range []string{"git", "bash", "meld", "bash-completion"} {
		hint := windowsInstallHint(pkg)
		if strings.Contains(hint, "sudo") || strings.Contains(hint, "apt-get") || strings.Contains(hint, "brew") {
			t.Errorf("windowsInstallHint(%q) = %q", pkg, hint)
		}
	}
	if got := windowsInstallHint("git"); got != "winget install Git.Git" {
		t.Errorf("git: %q", got)
	}
	if runtime.GOOS != "windows" {
		return
	}
	if got := installMiseFix(); strings.Contains(got, "mise.run") || !strings.Contains(got, "winget install jdx.mise") {
		t.Errorf("installMiseFix() = %q", got)
	}
}

func TestShellPath(t *testing.T) {
	p := filepath.Join("a", "b")
	if got := shellPath(p); got != "a/b" {
		t.Errorf("shellPath(%q) = %q", p, got)
	}
}
