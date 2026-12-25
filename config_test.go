package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
)

func TestParseUserConfig(t *testing.T) {
	cfg, err := parseUserConfig([]byte(`
profile = "guettli"

[[orgs]]
url = "github.com/acme/"
email = "me@acme.example"

[[orgs]]
url = "https://gitlab.com/group/sub"
email = "me@sub.example"
`), "config.toml")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Profile != "guettli" || len(cfg.Orgs) != 2 {
		t.Fatalf("got %+v", cfg)
	}
	if o := cfg.Orgs[0]; o.Host != "github.com" || o.Path != "acme" || o.Name != "acme" {
		t.Errorf("org 0: %+v", o)
	}
	if o := cfg.Orgs[1]; o.Host != "gitlab.com" || o.Path != "group/sub" || o.Name != "sub" {
		t.Errorf("org 1: %+v", o)
	}
}

// An empty file, and no file at all, mean: no profile, no orgs.
func TestUserConfigOptional(t *testing.T) {
	home := t.TempDir()
	cfg, err := loadUserConfig(home)
	if err != nil || cfg.Profile != "" || len(cfg.Orgs) != 0 {
		t.Fatalf("no file: %+v %v", cfg, err)
	}
	mustWrite(t, userConfigPath(home), "# nothing\n")
	cfg, err = loadUserConfig(home)
	if err != nil || cfg.Profile != "" || len(cfg.Orgs) != 0 {
		t.Fatalf("empty file: %+v %v", cfg, err)
	}
}

func TestParseUserConfigErrors(t *testing.T) {
	for _, tc := range []struct{ body, want string }{
		{`profil = "guettli"`, "unknown key(s)"},
		{`name = "Me"`, "git config --global user.name"},
		{`personal_email = "me@example.com"`, "git config --global user.email"},
		{`shell = "zsh"`, "bash only"},
		{"[[orgs]]\nurl = \"github.com/acme\"\nemail = \"a@b\"\nmail = \"x\"", "orgs.mail"},
		{`profile = "nobody"`, `unknown profile "nobody"`},
		{`profile = "../profiles"`, "unknown profile"},
		{"[[orgs]]\nurl = \"github.com\"\nemail = \"a@b\"", "invalid org url"},
		{"[[orgs]]\nurl = \"github.com/a*\"\nemail = \"a@b\"", "invalid org url"},
		{"[[orgs]]\nurl = \"github.com/acme\"\nemail = \"nope\"", "invalid email"},
		{"[[orgs]]\nurl = \"github.com/acme\"\nemail = \"a#b@c\"", "invalid email"},
		{"[[orgs]]\nurl = \"github.com/acme\"\nemail = \"a@b\"\n[[orgs]]\nurl = \"gitlab.com/ACME\"\nemail = \"a@c\"", "same name"},
		{"[[orgs]]\nurl = \"github.com/acme\"\nemail = \"a@b\"\n[[orgs]]\nurl = \"gitlab.com/acme\"\nemail = \"a@c\"", "same name"},
		{`profile = `, "could not parse"},
	} {
		_, err := parseUserConfig([]byte(tc.body), "config.toml")
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%q: want error with %q, got %v", tc.body, tc.want, err)
		}
	}
}

func testOrgs(t *testing.T) []OrgConfig {
	t.Helper()
	cfg, err := parseUserConfig([]byte("[[orgs]]\nurl = \"github.com/acme\"\nemail = \"me@acme.example\"\n"), "config.toml")
	if err != nil {
		t.Fatal(err)
	}
	return cfg.Orgs
}

// The orgs block goes to the end of ~/.gitconfig, stays there, and goes away
// without orgs. The user's lines stay as they are.
func TestGitconfigWithOrgs(t *testing.T) {
	orgs := testOrgs(t)
	user := "[user]\n    name = Me\n    email = me@example.com\n"
	with, err := gitconfigWithOrgs([]byte(user), orgs)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(with), user+"\n"+orgsBlockStart) || !strings.HasSuffix(string(with), orgsBlockEnd+"\n") {
		t.Fatalf("block not at the end:\n%s", with)
	}
	if !strings.Contains(string(with), "path = ~/.gitconfig-org-acme") {
		t.Errorf("no include of the org file:\n%s", with)
	}
	again, _ := gitconfigWithOrgs(with, orgs)
	if string(again) != string(with) {
		t.Errorf("not idempotent:\n%s", again)
	}
	// Something appended after the block (gh auth setup-git): the block
	// moves to the end again.
	appended := string(with) + "[credential]\n    helper = gh\n"
	moved, _ := gitconfigWithOrgs([]byte(appended), orgs)
	if !strings.HasSuffix(string(moved), orgsBlockEnd+"\n") || !strings.Contains(string(moved), "helper = gh") {
		t.Errorf("block not moved to the end:\n%s", moved)
	}
	without, _ := gitconfigWithOrgs(with, nil)
	if string(without) != user {
		t.Errorf("block not removed cleanly:\n%q", without)
	}
	// No orgs, no block: the file is not touched at all.
	odd := "[user]\n\temail = x@y\n\n\n"
	if got, _ := gitconfigWithOrgs([]byte(odd), nil); string(got) != odd {
		t.Errorf("file without block changed: %q", got)
	}
	for _, broken := range []string{
		user + orgsBlockStart + "\n",
		orgsBlockEnd + "\n" + user + orgsBlockStart + "\n",
		string(with) + string(with),
	} {
		if _, err := gitconfigWithOrgs([]byte(broken), orgs); err == nil {
			t.Errorf("a broken block is no error:\n%s", broken)
		}
	}
}

// With the block, git uses the org's email in the org's repositories, for
// ssh and https remotes, and the user's own email elsewhere.
func TestOrgEmailWithGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	if !gitAtLeast(gitVersion(), 2, 36) {
		t.Skip("git older than 2.36")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	orgs := testOrgs(t)
	gitconfig := filepath.Join(home, ".gitconfig")
	mustWrite(t, gitconfig, "[user]\n    email = me@example.com\n")
	if err := ensureOrgsBlock(gitconfig, orgs, "apply"); err != nil {
		t.Fatal(err)
	}
	cacheDir := cacheDirFor(home)
	if err := processConfig(orgConfig(home, orgs[0]), nil, cacheDir, "apply", false); err != nil {
		t.Fatal(err)
	}
	repo := filepath.Join(home, "repo")
	if out, err := exec.Command("git", "init", "-q", repo).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	for url, want := range map[string]string{
		"git@github.com:acme/x.git":      "me@acme.example",
		"https://github.com/acme/x":      "me@acme.example",
		"ssh://git@github.com/acme/x":    "me@acme.example",
		"https://github.com/acmeinc/x":   "me@example.com",
		"git@github.com:other/acme.git":  "me@example.com",
		"git@evilgithub.com:acme/x.git":  "me@example.com",
		"github.com:acme/x.git":          "me@acme.example",
		"https://gitlab.com/acme/x":      "me@example.com",
		"git@github.com:acme/sub/x.git":  "me@acme.example",
		"https://github.com/acme/sub/x/": "me@acme.example",
	} {
		exec.Command("git", "-C", repo, "remote", "remove", "origin").Run()
		if out, err := exec.Command("git", "-C", repo, "remote", "add", "origin", url).CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
		out, _ := exec.Command("git", "-C", repo, "config", "user.email").Output()
		if got := strings.TrimSpace(string(out)); got != want {
			t.Errorf("%s: email %q, want %q", url, got, want)
		}
	}
}

func TestGitAtLeast(t *testing.T) {
	for v, want := range map[string]bool{
		"2.36.0": true, "2.47.1.windows.1": true, "3.0": true, "2.34.1": false, "1.9": false, "": false,
	} {
		if gitAtLeast(v, 2, 36) != want {
			t.Errorf("%s: want %v", v, want)
		}
	}
}

// Every file of every profile is deployed somewhere: added to one of
// shellenv's files, or as a file of its own.
func TestProfileFilesKnown(t *testing.T) {
	profiles := availableProfiles()
	if len(profiles) == 0 {
		t.Fatal("no profiles")
	}
	for _, p := range profiles {
		for _, name := range profileFiles(p) {
			if _, ok := profileExtends[name]; !ok && profileOwnFile("/home/me", name) == "" {
				t.Errorf("profile %s: shellenv does not know what to do with %s", p, name)
			}
		}
	}
}

// Profile guettli extends the bashrc, the git config and starship.toml, and
// adds a mise and a direnv config. The rendered files are valid.
func TestProfileGuettli(t *testing.T) {
	home := "/home/me"
	configs := managedConfigs(home, UserConfig{Profile: "guettli"})
	rendered := map[string]string{}
	for _, c := range configs {
		b, err := renderConfig(c, c.Data)
		if err != nil {
			t.Fatalf("%s: %v", c.Source, err)
		}
		rendered[c.Destination] = string(b)
	}
	for dest, want := range map[string]string{
		shellenvBashrcPath(home):                                                  "direnv hook bash",
		filepath.Join(home, ".config", "git", "config"):                           "conflict-overview",
		filepath.Join(home, ".config", "starship.toml"):                           "[direnv]",
		filepath.Join(home, ".config", "direnv", "direnv.toml"):                   "hide_env_diff",
		filepath.Join(home, ".config", "mise", "conf.d", "shellenv-profile.toml"): "direnv =",
	} {
		if !strings.Contains(rendered[dest], want) {
			t.Errorf("%s: no %q", dest, want)
		}
	}
	for _, dest := range []string{
		filepath.Join(home, ".config", "starship.toml"),
		filepath.Join(home, ".config", "direnv", "direnv.toml"),
		filepath.Join(home, ".config", "mise", "conf.d", "shellenv-profile.toml"),
	} {
		var v map[string]any
		if _, err := toml.Decode(rendered[dest], &v); err != nil {
			t.Errorf("%s: %v", dest, err)
		}
	}
	// Without a profile: none of it, and direnv is not a base tool.
	for _, c := range managedConfigs(home, UserConfig{}) {
		b, _ := renderConfig(c, c.Data)
		if strings.Contains(string(b), "direnv") {
			t.Errorf("%s mentions direnv without a profile", c.Destination)
		}
	}
	tools, err := miseTools("guettli")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, tool := range tools {
		if _, ok := parseSemverLoose(tool.Version); !ok {
			t.Errorf("%s: version %q is not pinned", tool.Name, tool.Version)
		}
		found = found || tool.Name == "direnv"
	}
	if !found {
		t.Error("direnv is not a tool of profile guettli")
	}
}

// Files of a profile or an org which the config no longer has are removed
// (unless edited), and uninstall removes the rest.
func TestDroppedProfileAndOrgFiles(t *testing.T) {
	home := t.TempDir()
	cacheDir := cacheDirFor(home)
	cfg := UserConfig{Profile: "guettli", Orgs: testOrgs(t)}
	for _, c := range managedConfigs(home, cfg) {
		if err := processConfig(c, c.Data, cacheDir, "apply", false); err != nil {
			t.Fatal(err)
		}
	}
	direnv := filepath.Join(home, ".config", "direnv", "direnv.toml")
	miseProfile := filepath.Join(home, ".config", "mise", "conf.d", "shellenv-profile.toml")
	org := filepath.Join(home, ".gitconfig-org-acme")
	for _, p := range []string{direnv, miseProfile, org} {
		if _, err := os.Stat(p); err != nil {
			t.Fatal(err)
		}
	}
	if !strings.Contains(readFile(t, org), "email = me@acme.example") {
		t.Errorf("org file: %s", readFile(t, org))
	}
	// Nothing is dropped while the config is the same.
	if d := droppedConfigs(home, cacheDir, cfg, managedConfigs(home, cfg)); len(d) != 0 {
		t.Fatalf("dropped: %+v", d)
	}
	// The user edited the direnv config: it stays.
	mustWrite(t, direnv, readFile(t, direnv)+"# mine\n")

	none := UserConfig{}
	managed := managedConfigs(home, none)
	for _, c := range managed {
		if err := processConfig(c, c.Data, cacheDir, "apply", false); err != nil {
			t.Fatal(err)
		}
	}
	if err := removeRetired(cacheDir, "apply", droppedConfigs(home, cacheDir, none, managed)); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{miseProfile, org} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("%s not removed", p)
		}
	}
	if !strings.Contains(readFile(t, direnv), "# mine") {
		t.Error("edited direnv config removed")
	}
	if d := droppedConfigs(home, cacheDir, none, managed); len(d) != 0 {
		t.Errorf("still in the cache: %+v", d)
	}
	if strings.Contains(readFile(t, shellenvBashrcPath(home)), "direnv") {
		t.Error("bashrc still has the profile")
	}
}

// uninstall finds the profile and org files in the cache, also when the
// config is gone.
func TestDroppedConfigsForUninstall(t *testing.T) {
	home := t.TempDir()
	cacheDir := cacheDirFor(home)
	cfg := UserConfig{Profile: "guettli", Orgs: testOrgs(t)}
	for _, c := range managedConfigs(home, cfg) {
		if err := processConfig(c, c.Data, cacheDir, "apply", false); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range droppedConfigs(home, cacheDir, UserConfig{}, nil) {
		if err := uninstallFile(c, cacheDir); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []string{
		filepath.Join(home, ".config", "direnv", "direnv.toml"),
		filepath.Join(home, ".gitconfig-org-acme"),
	} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("%s not removed", p)
		}
	}
}
