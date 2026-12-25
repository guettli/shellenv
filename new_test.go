package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func bashrcConfig(home string) Config {
	return Config{
		Source:      shellenvBashrcSource,
		Destination: shellenvBashrcPath(home),
		EditHint:    "~/.bashrc",
	}
}

func mustWrite(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
}

// Edits are an error which names ~/.bashrc as the place for them; with
// --force the edited version is backed up, not lost.
func TestApplyEditedFileForceBacksUp(t *testing.T) {
	home := t.TempDir()
	cacheDir := cacheDirFor(home)
	c := bashrcConfig(home)
	if err := processConfig(c, TemplateData{}, cacheDir, "apply", false); err != nil {
		t.Fatal(err)
	}
	edited := "alias x=y\n" + readFile(t, c.Destination)
	mustWrite(t, c.Destination, edited)

	err := processConfig(c, TemplateData{}, cacheDir, "apply", false)
	if err == nil || !strings.Contains(err.Error(), "~/.bashrc") {
		t.Fatalf("want error naming ~/.bashrc, got %v", err)
	}
	if err := processConfig(c, TemplateData{}, cacheDir, "apply", true); err != nil {
		t.Fatal(err)
	}
	if readFile(t, backupPath(cacheDir, c.Destination)) != edited {
		t.Error("the edited version was not backed up")
	}
}

// A pre-existing ~/.bashrc is backed up on the first apply, and uninstall
// restores it.
func TestAdoptAndUninstallRestores(t *testing.T) {
	home := t.TempDir()
	cacheDir := cacheDirFor(home)
	c := bashrcConfig(home)
	orig := "# Ubuntu default bashrc\n"
	mustWrite(t, c.Destination, orig)
	if err := processConfig(c, TemplateData{}, cacheDir, "apply", false); err != nil {
		t.Fatal(err)
	}
	if readFile(t, backupPath(cacheDir, c.Destination)) != orig {
		t.Fatal("original not backed up")
	}
	if err := uninstallFile(c, cacheDir); err != nil {
		t.Fatal(err)
	}
	if readFile(t, c.Destination) != orig {
		t.Error("uninstall did not restore the original")
	}
}

// uninstall keeps a managed file the user edited.
func TestUninstallKeepsEditedFile(t *testing.T) {
	home := t.TempDir()
	cacheDir := cacheDirFor(home)
	c := bashrcConfig(home)
	if err := processConfig(c, TemplateData{}, cacheDir, "apply", false); err != nil {
		t.Fatal(err)
	}
	edited := readFile(t, c.Destination) + "alias x=y\n"
	mustWrite(t, c.Destination, edited)
	if err := uninstallFile(c, cacheDir); err != nil {
		t.Fatal(err)
	}
	if readFile(t, c.Destination) != edited {
		t.Error("edited file was removed")
	}
}

// A symlinked ~/.bashrc (GNU stow) must not be written through.
func TestSymlinkIsNotWrittenThrough(t *testing.T) {
	home := t.TempDir()
	cacheDir := cacheDirFor(home)
	c := bashrcConfig(home)
	target := filepath.Join(home, "stow", "bashrc")
	mustWrite(t, target, "mine\n")
	if err := os.MkdirAll(filepath.Dir(c.Destination), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, c.Destination); err != nil {
		t.Fatal(err)
	}
	if err := processConfig(c, TemplateData{}, cacheDir, "apply", false); err != nil {
		t.Fatal(err)
	}
	if readFile(t, target) != "mine\n" {
		t.Error("symlink target was overwritten")
	}
	if fi, err := os.Lstat(backupPath(cacheDir, c.Destination)); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Errorf("symlink not backed up as a link: %v", err)
	}
}

func TestIsNewer(t *testing.T) {
	cases := []struct {
		latest, current string
		want            bool
	}{
		{"v0.2.0", "v0.1.9", true},
		{"v0.1.0", "v0.1.0", false},
		{"v0.1.0", "v0.10.0", false},
		{"v1.0.0", "dev", false},
		{"v1.0.0", "v0.0.0-20261118-abcdef", true},
		// Pseudo-versions (a commit, `go install ...@<sha>`) were chosen on
		// purpose: not outdated.
		{"v1.0.0", "v0.0.0-20261118172249-cdeafc1a2b3c", false},
		{"v0.1.17", "v0.1.16-0.20261218172249-cdeafc1a2b3c", false},
		{"v0.1.17", "v0.1.16-0.20261218172249-cdeafc1a2b3c+dirty", false},
		{"v0.2.0", "v0.1.16-rc.1", true},
		{"v0.1.17", "v0.1.16+dirty", false},
	}
	for _, c := range cases {
		if got := isNewer(c.latest, c.current); got != c.want {
			t.Errorf("isNewer(%q, %q) = %v", c.latest, c.current, got)
		}
	}
}

func TestVerifyChecksum(t *testing.T) {
	data := []byte("hello")
	sums := []byte("2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824  shellenv_linux_amd64.tar.gz\n")
	if err := verifyChecksum(sums, "shellenv_linux_amd64.tar.gz", data); err != nil {
		t.Error(err)
	}
	if err := verifyChecksum(sums, "shellenv_linux_amd64.tar.gz", []byte("evil")); err == nil {
		t.Error("mismatch not detected")
	}
	if err := verifyChecksum(sums, "other.tar.gz", data); err == nil {
		t.Error("missing entry not detected")
	}
}

// Without a pre-commit config, the managed pre-commit hook runs the
// repository's own hook from .git/hooks, which git skips because
// core.hooksPath is set.
func TestPreCommitRunsRepoHook(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := t.TempDir()
	hooksDir := filepath.Join(dir, "hooks")
	hook := filepath.Join(hooksDir, "pre-commit")
	body, err := templatesFS.ReadFile("templates/git/hooks/pre-commit")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(hooksDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hook, body, 0755); err != nil {
		t.Fatal(err)
	}
	repo := filepath.Join(dir, "repo")
	run := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	if err := os.MkdirAll(repo, 0755); err != nil {
		t.Fatal(err)
	}
	run("init", "-q")
	run("config", "core.hooksPath", hooksDir)
	marker := filepath.Join(dir, "ran")
	mustWrite(t, filepath.Join(repo, ".git", "hooks", "pre-commit"), "#!/bin/sh\ntouch "+marker+"\n")
	if err := os.Chmod(filepath.Join(repo, ".git", "hooks", "pre-commit"), 0755); err != nil {
		t.Fatal(err)
	}
	run("-c", "user.name=t", "-c", "user.email=t@x", "commit", "-q", "--allow-empty", "-m", "x")
	if _, err := os.Stat(marker); err != nil {
		t.Error("the repository's pre-commit hook did not run")
	}
}

// The global hook blocks a commit when betterleaks reports a secret, in a
// repository without any hook config.
func TestPreCommitBetterleaksBlocks(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := t.TempDir()
	hooksDir := filepath.Join(dir, "hooks")
	body, err := templatesFS.ReadFile("templates/git/hooks/pre-commit")
	if err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(hooksDir, "pre-commit"), string(body))
	if err := os.Chmod(filepath.Join(hooksDir, "pre-commit"), 0755); err != nil {
		t.Fatal(err)
	}
	// A fake betterleaks: "version" works, a scan finds a leak (exit 1).
	bin := filepath.Join(dir, "bin")
	mustWrite(t, filepath.Join(bin, "betterleaks"), "#!/bin/sh\n[ \"$1\" = version ] && exit 0\necho leak >&2\nexit 1\n")
	if err := os.Chmod(filepath.Join(bin, "betterleaks"), 0755); err != nil {
		t.Fatal(err)
	}
	repo := filepath.Join(dir, "repo")
	git := func(args ...string) ([]byte, error) {
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
			"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
		return cmd.CombinedOutput()
	}
	if err := os.MkdirAll(repo, 0755); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"init", "-q"}, {"config", "core.hooksPath", hooksDir}} {
		if out, err := git(args...); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	out, err := git("-c", "user.name=t", "-c", "user.email=t@x", "commit", "-q", "--allow-empty", "-m", "x")
	if err == nil || !strings.Contains(string(out), "betterleaks found a secret") {
		t.Fatalf("commit was not blocked: %v\n%s", err, out)
	}
}

// Renovate bumps exact versions in templates/mise/shellenv.toml; "latest"
// would never be updated and differs between machines.
func TestBaseToolsArePinned(t *testing.T) {
	tools, err := baseMiseTools()
	if err != nil {
		t.Fatal(err)
	}
	if len(tools) == 0 {
		t.Fatal("no tools")
	}
	for _, tool := range tools {
		if _, ok := parseSemverLoose(tool.Version); !ok {
			t.Errorf("%s: version %q is not pinned", tool.Name, tool.Version)
		}
	}
}

// parseSemverLoose accepts "1", "1.2" and "1.2.3", plus a trailing letter
// (tmux: "3.8", "3.8a").
func parseSemverLoose(v string) ([]int, bool) {
	var out []int
	if n := len(v); n > 1 && v[n-1] >= 'a' && v[n-1] <= 'z' {
		v = v[:n-1]
	}
	for _, p := range strings.Split(v, ".") {
		n := 0
		if p == "" {
			return nil, false
		}
		for _, c := range p {
			if c < '0' || c > '9' {
				return nil, false
			}
			n = n*10 + int(c-'0')
		}
		out = append(out, n)
	}
	return out, len(out) >= 1 && len(out) <= 3
}

func TestWriteGenerated(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a", "kubectl.bash")
	changed, err := writeGenerated(path, []byte("x\n"))
	if err != nil || !changed {
		t.Fatalf("first write: changed=%v err=%v", changed, err)
	}
	if fi, err := os.Stat(path); err != nil || fi.Mode().Perm() != 0644 {
		t.Errorf("mode: %v %v", fi.Mode(), err)
	}
	if changed, err := writeGenerated(path, []byte("x\n")); err != nil || changed {
		t.Errorf("same content: changed=%v err=%v", changed, err)
	}
	if changed, err := writeGenerated(path, []byte("y\n")); err != nil || !changed || readFile(t, path) != "y\n" {
		t.Errorf("new content: changed=%v err=%v", changed, err)
	}
}

// The alias `k` is completed by __start_kubectl, so .bashrc must source the
// kubectl completion script before registering it (#13).
func TestBashrcLoadsKubectlCompletionBeforeK(t *testing.T) {
	body, err := templatesFS.ReadFile(shellenvBashrcSource)
	if err != nil {
		t.Fatal(err)
	}
	s := string(body)
	load := strings.Index(s, `source "$HOME/.cache/shellenv/completions/kubectl.bash"`)
	reg := strings.Index(s, "complete -o default -F __start_kubectl k")
	if load < 0 || reg < 0 || reg < load {
		t.Errorf("load=%d register=%d", load, reg)
	}
}

// fakeKubectl puts a kubectl script with the given body first on PATH.
func fakeKubectl(t *testing.T, body string) {
	t.Helper()
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "kubectl"), "#!/bin/sh\n"+body+"\n")
	if err := os.Chmod(filepath.Join(dir, "kubectl"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":/usr/bin:/bin")
}

func TestEnsureCompletions(t *testing.T) {
	home := t.TempDir()
	bashFile := filepath.Join(completionsDir(home), "kubectl.bash")

	fakeKubectl(t, `echo "# $2"; echo "__start_kubectl() { :; }"; true`)
	ensureCompletions(home, "diff")
	if _, err := os.Stat(bashFile); err == nil {
		t.Fatal("diff wrote a file")
	}
	ensureCompletions(home, "apply")
	if !strings.Contains(readFile(t, bashFile), "# bash") {
		t.Error("bash completion not cached")
	}

	// A failing kubectl keeps the old file.
	fakeKubectl(t, `echo "mise ERROR not installed" >&2; exit 1`)
	ensureCompletions(home, "apply")
	if !strings.Contains(readFile(t, bashFile), "# bash") {
		t.Error("failing kubectl changed the cached file")
	}

	// Output that is no completion script is not cached.
	fakeKubectl(t, `echo "Please upgrade kubectl"`)
	ensureCompletions(home, "apply")
	if strings.Contains(readFile(t, bashFile), "upgrade") {
		t.Error("garbage cached")
	}
}

func TestKubectlCompletionTimeout(t *testing.T) {
	old := completionTimeout
	completionTimeout = 200 * time.Millisecond
	defer func() { completionTimeout = old }()
	// No exec: a wrapper whose child keeps stdout open.
	fakeKubectl(t, `sleep 30`)
	start := time.Now()
	_, err := kubectlCompletion()
	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Errorf("want timeout, got %v", err)
	}
	if time.Since(start) > 10*time.Second {
		t.Error("did not stop at the timeout")
	}
}

func TestKubectlCompletionErrorShowsStderr(t *testing.T) {
	fakeKubectl(t, `echo "mise ERROR kubectl@1.2.3 not installed" >&2; exit 1`)
	_, err := kubectlCompletion()
	if err == nil || !strings.Contains(err.Error(), "not installed") {
		t.Errorf("want stderr in the error, got %v", err)
	}
}

func TestParseMiseToolsOS(t *testing.T) {
	data := []byte(`[tools]
bat = "0.26.1"
eza = { version = "0.23.5", os = ["linux"] }
"github:atuinsh/atuin" = "18.26.0"
tmux = { version = "3.8", os = ["linux", "macos"] }
`)
	for _, tc := range []struct {
		os   string
		want string
	}{
		{"linux", "bat@0.26.1 eza@0.23.5 github:atuinsh/atuin@18.26.0 tmux@3.8"},
		{miseOS("darwin"), "bat@0.26.1 github:atuinsh/atuin@18.26.0 tmux@3.8"},
		{"windows", "bat@0.26.1 github:atuinsh/atuin@18.26.0"},
	} {
		tools, err := parseMiseTools(data, tc.os)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, tool := range tools {
			got = append(got, tool.String())
		}
		if strings.Join(got, " ") != tc.want {
			t.Errorf("%s: got %v, want %s", tc.os, got, tc.want)
		}
	}
}

// macOS gets the same tools as Linux (tmux is only left out on Windows).
func TestBaseToolsMacOS(t *testing.T) {
	data, err := templatesFS.ReadFile("templates/mise/shellenv.toml")
	if err != nil {
		t.Fatal(err)
	}
	linux, _ := parseMiseTools(data, "linux")
	mac, err := parseMiseTools(data, "macos")
	if err != nil {
		t.Fatal(err)
	}
	if len(mac) != len(linux) {
		t.Errorf("macOS tools: %v", mac)
	}
}

// fakeMise puts a mise on PATH which knows only the given registry names.
func fakeMise(t *testing.T, version string, known ...string) string {
	dir := t.TempDir()
	script := "#!/bin/sh\ncase \"$1\" in\n--version) echo '" + version + " linux-x64 (2026-01-01)' ;;\nregistry) cat <<'EOF'\n"
	for _, k := range known {
		script += k + "    aqua:x/" + k + "\n"
	}
	script += "EOF\n;;\ntool) [ \"$2\" = aliased ] ;;\n*) exit 1 ;;\nesac\n"
	if err := os.WriteFile(filepath.Join(dir, "mise"), []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return dir
}

func TestMiseTooOld(t *testing.T) {
	tools := []miseTool{{"bat", "1"}, {"micro", "2"}, {"aqua:foo/bar", "3"}, {"aliased", "4"}}

	fakeMise(t, "2026.11.6", "bat", "micro")
	if p, _ := miseTooOld(tools); p != "" {
		t.Errorf("current mise reported as too old: %s", p)
	}

	dir := fakeMise(t, "2026.5.12", "bat")
	p, fix := miseTooOld(tools)
	if !strings.Contains(p, "mise 2026.5.12") || !strings.Contains(p, "does not know micro") || strings.Contains(p, "aqua:") {
		t.Errorf("problem: %q", p)
	}
	if !strings.Contains(p, filepath.Join(dir, "mise")) || !strings.Contains(p, "Several mise") {
		t.Errorf("should name both mise on PATH: %q", p)
	}
	if !strings.HasSuffix(fix, "shellenv apply") {
		t.Errorf("fix: %q", fix)
	}
}

func TestMiseUpdateHint(t *testing.T) {
	for _, tc := range []struct{ path, real, want string }{
		{"/home/me/.nix-profile/bin/mise", "/nix/store/abc-mise/bin/mise", "nix profile upgrade mise"},
		{"/run/current-system/sw/bin/mise", "/nix/store/abc-mise/bin/mise", "update mise in your NixOS"},
		{"/etc/profiles/per-user/me/bin/mise", "/nix/store/abc-mise/bin/mise", "update mise in your NixOS"},
		{"/home/me/.local/state/nix/profile/bin/mise", "/nix/store/abc-mise/bin/mise", "nix profile upgrade mise"},
		{"/usr/local/bin/mise", "/usr/local/bin/mise", "mise self-update"},
		{"/snap/bin/mise", "/usr/bin/snap", "sudo snap refresh mise"},
		{"/opt/homebrew/bin/mise", "/opt/homebrew/Cellar/mise/1/bin/mise", "brew upgrade mise"},
		{"/home/me/.local/bin/mise", "/home/me/.local/bin/mise", "mise self-update"},
	} {
		if got := miseUpdateHint(tc.path, tc.real); !strings.HasPrefix(got, tc.want) {
			t.Errorf("%s: %q", tc.path, got)
		}
	}
}

// apply removes a file that an older shellenv managed, if it is unchanged,
// and keeps it if the user edited it.
func TestRemoveRetired(t *testing.T) {
	for _, edited := range []bool{false, true} {
		home := t.TempDir()
		cacheDir := cacheDirFor(home)
		c := retiredConfigs(home)[0]
		mustWrite(t, cacheFileFor(c, cacheDir), "old\n")
		body := "old\n"
		if edited {
			body = "mine\n"
		}
		mustWrite(t, c.Destination, body)
		if err := removeRetired(cacheDir, "apply", retiredConfigs(home)); err != nil {
			t.Fatal(err)
		}
		_, err := os.Stat(c.Destination)
		if edited && err != nil {
			t.Error("edited retired file was removed")
		}
		if !edited && !os.IsNotExist(err) {
			t.Error("unchanged retired file was not removed")
		}
		if _, err := os.Stat(cacheFileFor(c, cacheDir)); !os.IsNotExist(err) {
			t.Error("cache entry of the retired file was not removed")
		}
	}
}

func withSkel(t *testing.T, body string) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "skel-bashrc")
	mustWrite(t, p, body)
	old := skelBashrc
	skelBashrc = p
	t.Cleanup(func() { skelBashrc = old })
}

// apply adds the block once to the user's ~/.bashrc and keeps everything else,
// also lines an installer appended. uninstall removes only the block.
func TestBashrcBlock(t *testing.T) {
	home := t.TempDir()
	cacheDir := cacheDirFor(home)
	rc := filepath.Join(home, ".bashrc")
	mine := "alias old=yes\n"
	mustWrite(t, rc, mine)
	for i := 0; i < 2; i++ {
		if err := ensureBashrc(home, cacheDir, "apply"); err != nil {
			t.Fatal(err)
		}
	}
	got := readFile(t, rc)
	if !strings.HasPrefix(got, bashrcBlockStart) || !strings.HasSuffix(got, mine) || strings.Count(got, bashrcBlockStart) != 1 {
		t.Fatalf("~/.bashrc = %q", got)
	}
	mustWrite(t, rc, got+"export FROM_INSTALLER=1\n")
	if err := ensureBashrc(home, cacheDir, "apply"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(readFile(t, rc), "FROM_INSTALLER") {
		t.Error("appended line was removed")
	}
	if err := removeBashrcBlock(home, cacheDir); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, rc); got != mine+"export FROM_INSTALLER=1\n" {
		t.Errorf("after uninstall ~/.bashrc = %q", got)
	}
}

// Without ~/.bashrc, apply starts from the distribution's default.
func TestBashrcFromSkel(t *testing.T) {
	withSkel(t, "# skel\n")
	home := t.TempDir()
	if err := ensureBashrc(home, cacheDirFor(home), "apply"); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, filepath.Join(home, ".bashrc")); got != bashrcBlock()+"\n# skel\n" {
		t.Errorf("~/.bashrc = %q", got)
	}
}

// A ~/.bashrc written by an older shellenv: the user's original comes back
// from the backup (or the default, if there was none), plus the block. An
// edited old file is saved first.
func TestBashrcMigratesLegacy(t *testing.T) {
	for _, tc := range []struct {
		name             string
		original         string // "" = no backup
		edited, wantSkel bool
	}{
		{"backup", "alias orig=1\n", false, false},
		{"no backup", "", false, true},
		{"edited", "alias orig=1\n", true, false},
		{"appended", "alias orig=1\n", false, false},
		{"appended no newline", "alias orig=1", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			withSkel(t, "# skel\n")
			home := t.TempDir()
			cacheDir := cacheDirFor(home)
			rc := filepath.Join(home, ".bashrc")
			old := managedHeader + "# old managed body\n"
			mustWrite(t, cacheFileFor(Config{Source: legacyBashrcSource}, cacheDir), old)
			if tc.original != "" {
				mustWrite(t, backupPath(cacheDir, rc), tc.original)
			}
			current := old
			if tc.edited {
				current = managedHeader + "export MINE=1\n# old managed body\n"
			}
			if strings.HasPrefix(tc.name, "appended") {
				current += "export CONDA=1\n"
			}
			mustWrite(t, rc, current)
			if err := ensureBashrc(home, cacheDir, "apply"); err != nil {
				t.Fatal(err)
			}
			got := readFile(t, rc)
			want := tc.original
			if tc.wantSkel {
				want = "# skel\n"
			}
			if !strings.HasPrefix(got, bashrcBlockStart) || !strings.Contains(got, want) || isLegacyBashrc([]byte(got)) {
				t.Errorf("~/.bashrc = %q", got)
			}
			if _, err := os.Stat(cacheFileFor(Config{Source: legacyBashrcSource}, cacheDir)); !os.IsNotExist(err) {
				t.Error("legacy cache entry not removed")
			}
			if strings.HasPrefix(tc.name, "appended") && !strings.HasSuffix(got, "alias orig=1\nexport CONDA=1\n") {
				t.Errorf("appended line not kept: %q", got)
			}
			if tc.edited {
				matches, _ := filepath.Glob(backupPath(cacheDir, rc) + ".*")
				if len(matches) != 1 || !strings.Contains(readFile(t, matches[0]), "MINE") {
					t.Errorf("edited old ~/.bashrc not saved: %v", matches)
				}
			}
		})
	}
}

// A managed file with the right content but the wrong mode (a hook that lost
// its execute bit) gets its mode back.
func TestApplyRepairsMode(t *testing.T) {
	home := t.TempDir()
	cacheDir := cacheDirFor(home)
	c := Config{Source: "templates/git/hooks/pre-commit", Destination: filepath.Join(home, "hooks", "pre-commit"), Mode: 0755, NoHeader: true}
	for i := 0; i < 2; i++ {
		if err := processConfig(c, c.Data, cacheDir, "apply", false); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			if err := os.Chmod(c.Destination, 0644); err != nil {
				t.Fatal(err)
			}
		}
	}
	info, err := os.Stat(c.Destination)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0755 {
		t.Errorf("mode = %v, want 0755", info.Mode().Perm())
	}
}

// The "Committing as" line uses git's comment character, so git strips it
// again: a real commit keeps only the message.
func TestPrepareCommitMsgCommentChar(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	src, err := os.ReadFile("templates/git/hooks/prepare-commit-msg")
	if err != nil {
		t.Fatal(err)
	}
	for _, cfg := range [][]string{
		nil,
		{"core.commentChar", ";"},
		{"core.commentChar", "auto"},
		{"core.commentString", "//"},
	} {
		dir := t.TempDir()
		hooks := filepath.Join(dir, "hooks")
		if err := os.MkdirAll(hooks, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(hooks, "prepare-commit-msg"), src, 0755); err != nil {
			t.Fatal(err)
		}
		editor := filepath.Join(dir, "editor")
		mustWrite(t, editor, "#!/bin/sh\n{ echo subject; cat \"$1\"; } > \"$1.t\" && mv \"$1.t\" \"$1\"\n")
		if err := os.Chmod(editor, 0755); err != nil {
			t.Fatal(err)
		}
		repo := filepath.Join(dir, "repo")
		git := func(args ...string) string {
			t.Helper()
			cmd := exec.Command("git", args...)
			cmd.Dir = repo
			cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1", "GIT_EDITOR="+editor)
			out, err := cmd.Output()
			if err != nil {
				t.Fatalf("git %v: %v", args, err)
			}
			return string(out)
		}
		if err := os.MkdirAll(repo, 0755); err != nil {
			t.Fatal(err)
		}
		git("init", "-q")
		git("config", "user.email", "a@b.c")
		git("config", "user.name", "A")
		git("config", "core.hooksPath", hooks)
		if cfg != nil {
			git("config", cfg[0], cfg[1])
		}
		git("commit", "-q", "--allow-empty")
		if got := git("log", "-1", "--format=%B"); strings.TrimSpace(got) != "subject" {
			t.Errorf("config %v: message = %q", cfg, got)
		}
	}
}

// With core.hooksPath set globally, the repository's own commit-msg hook
// still runs, through the passthrough hook.
func TestPassthroughHook(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	src, err := os.ReadFile("templates/git/hooks/passthrough")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	hooks := filepath.Join(dir, "hooks")
	if err := os.MkdirAll(hooks, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hooks, "commit-msg"), addManagedHeader(src), 0755); err != nil {
		t.Fatal(err)
	}
	repo := filepath.Join(dir, "repo")
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	if err := os.MkdirAll(repo, 0755); err != nil {
		t.Fatal(err)
	}
	git("init", "-q")
	git("config", "user.email", "a@b.c")
	git("config", "user.name", "A")
	git("config", "core.hooksPath", hooks)
	marker := filepath.Join(dir, "ran")
	own := filepath.Join(repo, ".git", "hooks", "commit-msg")
	mustWrite(t, own, "#!/bin/sh\necho \"$1\" > "+marker+"\n")
	if err := os.Chmod(own, 0755); err != nil {
		t.Fatal(err)
	}
	git("commit", "-q", "--allow-empty", "-m", "x")
	if !strings.Contains(readFile(t, marker), "COMMIT_EDITMSG") {
		t.Error("the repository's commit-msg hook did not get its argument")
	}
}

// Every managed file has its own cache baseline.
func TestManagedConfigsUniqueCache(t *testing.T) {
	seen := map[string]string{}
	for _, c := range managedConfigs(t.TempDir(), UserConfig{Profile: "guettli", Orgs: []OrgConfig{{Name: "a"}, {Name: "b"}}}) {
		k := cacheFileFor(c, "cache")
		if other, ok := seen[k]; ok {
			t.Errorf("%s and %s share the cache file %s", c.Destination, other, k)
		}
		seen[k] = c.Destination
	}
}

// Without a login profile, apply creates ~/.bash_profile, and uninstall
// removes it again. An existing ~/.profile is left alone.
func TestBashProfile(t *testing.T) {
	home := t.TempDir()
	if err := ensureBashProfile(home, "apply"); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(home, ".bash_profile")
	if readFile(t, p) != bashProfile {
		t.Fatal("~/.bash_profile not created")
	}
	if err := removeBashProfile(home); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Error("~/.bash_profile not removed")
	}
	mustWrite(t, filepath.Join(home, ".profile"), "# mine\n")
	if err := ensureBashProfile(home, "apply"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Error("~/.bash_profile created although ~/.profile exists")
	}
}

func TestMacBashCompletionFix(t *testing.T) {
	files := func(names ...string) func(string) bool {
		return func(name string) bool {
			return slices.Contains(names, name)
		}
	}
	const v1, v2 = "bash_completion", "profile.d/bash_completion.sh"
	for _, tc := range []struct {
		login string
		files []string
		fix   string
	}{
		{"/bin/bash", nil, "brew install bash-completion"},
		{"/bin/bash", []string{v1}, ""},
		{"/bin/bash", []string{v2}, "brew uninstall bash-completion@2 && brew install bash-completion"},
		{"/opt/homebrew/bin/bash", nil, "brew install bash-completion@2"},
		{"/opt/homebrew/bin/bash", []string{v2}, ""},
		{"/usr/local/bin/bash", []string{v1}, ""},
		{"/bin/zsh", nil, "brew install bash-completion"},
	} {
		fix, problem := macBashCompletionFix(tc.login, files(tc.files...))
		if fix != tc.fix || (fix == "") != (problem == "") {
			t.Errorf("%s %v: fix %q, problem %q; want fix %q", tc.login, tc.files, fix, problem, tc.fix)
		}
	}
}

// bash reads only the first login file that exists; apply and doctor warn
// when it does not load ~/.bashrc (Homebrew's installer suggests a
// ~/.bash_profile with only `brew shellenv`).
func TestBashLoginFile(t *testing.T) {
	home := t.TempDir()
	if name, _ := bashLoginFile(home); name != "" {
		t.Errorf("empty home: %q", name)
	}
	mustWrite(t, filepath.Join(home, ".profile"), "[ -f ~/.bashrc ] && . ~/.bashrc\n")
	mustWrite(t, filepath.Join(home, ".bash_profile"), `eval "$(/opt/homebrew/bin/brew shellenv)"`+"\n")
	if name, loads := bashLoginFile(home); name != ".bash_profile" || loads {
		t.Errorf("brew-only .bash_profile: %q, %v", name, loads)
	}
	mustWrite(t, filepath.Join(home, ".bash_profile"), bashProfile)
	if name, loads := bashLoginFile(home); name != ".bash_profile" || !loads {
		t.Errorf("shellenv's .bash_profile: %q, %v", name, loads)
	}
}
