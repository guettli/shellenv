package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestInstalledByMise(t *testing.T) {
	for _, tc := range []struct {
		exe  string
		want string
	}{
		{"/home/me/.local/share/mise/installs/github-guettli-shellenv/0.1.23/shellenv", shellenvMiseTool},
		{"/data/mise/installs/github-guettli-shellenv/latest/shellenv", shellenvMiseTool},
		{"/home/me/.local/share/mise/installs/go-github-com-guettli-shellenv/0.1.10/bin/shellenv", shellenvMiseToolGo},
		{"/data/mise/installs/go-github-com-guettli-shellenv/latest/bin/shellenv", shellenvMiseToolGo},
		{"/home/me/.local/bin/shellenv", ""},
		{"/home/me/go/bin/shellenv", ""},
	} {
		if got := installedWith(tc.exe); got != tc.want {
			t.Errorf("installedWith(%q) = %q, want %q", tc.exe, got, tc.want)
		}
		if got := installedByMise(tc.exe); got != (tc.want != "") {
			t.Errorf("installedByMise(%q) = %v", tc.exe, got)
		}
	}
}

func TestRunningProgram(t *testing.T) {
	exe, err := runningProgram()
	if err != nil || !filepath.IsAbs(exe) {
		t.Fatalf("runningProgram() = %q, %v", exe, err)
	}
	if _, err := os.Stat(exe); err != nil {
		t.Error(err)
	}
}

func TestInstallScriptLeftover(t *testing.T) {
	home := t.TempDir()
	miseExe := filepath.Join(home, ".local/share/mise/installs/github-guettli-shellenv/1.0.0/shellenv")
	local := filepath.Join(home, ".local", "bin", binaryName(runtime.GOOS))

	if p, _ := installScriptLeftover(home, miseExe); p != "" {
		t.Errorf("no ~/.local/bin/shellenv: got %q", p)
	}
	if err := os.MkdirAll(filepath.Dir(local), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(local, nil, 0755); err != nil {
		t.Fatal(err)
	}
	if p, fix := installScriptLeftover(home, miseExe); !strings.Contains(p, "second shellenv") || fix != "rm "+shellPath(local) {
		t.Errorf("running from mise: got %q, %q", p, fix)
	}
	// install.sh's program is the normal install.
	if p, _ := installScriptLeftover(home, local); p != "" {
		t.Errorf("running install.sh's program: got %q", p)
	}
}

func TestArchiveName(t *testing.T) {
	for _, tc := range []struct{ goos, goarch, want string }{
		{"linux", "amd64", "shellenv_linux_amd64.tar.gz"},
		{"darwin", "arm64", "shellenv_darwin_arm64.tar.gz"},
		{"windows", "amd64", "shellenv_windows_amd64.zip"},
	} {
		if got := archiveNameFor(tc.goos, tc.goarch); got != tc.want {
			t.Errorf("archiveNameFor(%q, %q) = %q, want %q", tc.goos, tc.goarch, got, tc.want)
		}
	}
}

func TestExtractBinary(t *testing.T) {
	var tgz bytes.Buffer
	gz := gzip.NewWriter(&tgz)
	tw := tar.NewWriter(gz)
	for _, f := range []struct{ name, body string }{{"README.md", "readme"}, {"shellenv", "linux-bin"}} {
		if err := tw.WriteHeader(&tar.Header{Name: f.name, Mode: 0755, Size: int64(len(f.body)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(f.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	if got, err := extractBinary(tgz.Bytes(), "shellenv_linux_amd64.tar.gz", "shellenv"); err != nil || string(got) != "linux-bin" {
		t.Errorf("tar.gz: got %q, %v", got, err)
	}

	var zbuf bytes.Buffer
	zw := zip.NewWriter(&zbuf)
	for _, f := range []struct{ name, body string }{{"LICENSE", "license"}, {"shellenv.exe", "windows-bin"}} {
		w, err := zw.Create(f.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(f.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if got, err := extractBinary(zbuf.Bytes(), "shellenv_windows_amd64.zip", "shellenv.exe"); err != nil || string(got) != "windows-bin" {
		t.Errorf("zip: got %q, %v", got, err)
	}
	if _, err := extractBinary(zbuf.Bytes(), "shellenv_windows_amd64.zip", "missing.exe"); err == nil {
		t.Error("zip: want an error for a missing file")
	}
}

func TestReplaceProgram(t *testing.T) {
	exe := filepath.Join(t.TempDir(), binaryName(runtime.GOOS))
	if err := os.WriteFile(exe, []byte("old"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := replaceProgram(exe, []byte("new")); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, exe); got != "new" {
		t.Errorf("got %q", got)
	}
	if _, err := os.Stat(exe + ".new"); !os.IsNotExist(err) {
		t.Errorf("%s.new left behind: %v", exe, err)
	}
}
