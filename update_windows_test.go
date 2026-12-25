package main

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// mise links installs/<tool>/latest as a directory junction, which
// EvalSymlinks can't resolve (see resolveProgram).
func TestResolveProgramThroughJunction(t *testing.T) {
	installs := filepath.Join(t.TempDir(), "mise", "installs", "github-guettli-shellenv")
	version := filepath.Join(installs, "1.0.0")
	if err := os.MkdirAll(version, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(version, "shellenv.exe"), nil, 0755); err != nil {
		t.Fatal(err)
	}
	latest := filepath.Join(installs, "latest")
	if out, err := exec.Command("cmd", "/c", "mklink", "/J", latest, version).CombinedOutput(); err != nil {
		t.Fatalf("mklink /J: %v\n%s", err, out)
	}
	path := filepath.Join(latest, "shellenv.exe")
	_, err := filepath.EvalSymlinks(path)
	t.Logf("EvalSymlinks through the junction: %v", err)
	exe := resolveProgram(path)
	if _, err := os.Stat(exe); err != nil {
		t.Error(err)
	}
	if !installedByMise(exe) {
		t.Errorf("installedByMise(%q) = false", exe)
	}
}

func TestInstalledByMiseWindowsPath(t *testing.T) {
	for exe, want := range map[string]string{
		`C:\Users\me\AppData\Local\mise\installs\github-guettli-shellenv\latest\shellenv.exe`:            shellenvMiseTool,
		`C:\Users\me\AppData\Local\mise\installs\go-github-com-guettli-shellenv\latest\bin\shellenv.exe`: shellenvMiseToolGo,
		`C:\Users\me\.local\bin\shellenv.exe`:                                                            "",
	} {
		if got := installedWith(exe); got != want {
			t.Errorf("installedWith(%q) = %q, want %q", exe, got, want)
		}
	}
}

// Windows can't overwrite a running program, but it can rename it.
func TestReplaceRunningProgramWindows(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "shellenv.exe")
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exe, b, 0755); err != nil {
		t.Fatal(err)
	}
	// The copy runs TestHelperWaitForStdin, which waits until stdin closes.
	cmd := exec.Command(exe, "-test.run=^TestHelperWaitForStdin$", "-test.timeout=1m")
	cmd.Env = append(os.Environ(), "SHELLENV_TEST_HELPER=1")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		stdin.Close()
		cmd.Process.Kill()
		cmd.Wait()
	}()
	if err := replaceProgram(exe, []byte("new")); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, exe); got != "new" {
		t.Errorf("got %q", got)
	}
}

func TestHelperWaitForStdin(t *testing.T) {
	if os.Getenv("SHELLENV_TEST_HELPER") != "1" {
		t.Skip("only a helper for TestReplaceRunningProgramWindows")
	}
	io.Copy(io.Discard, os.Stdin)
}
