package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

// The optional config file. Without it shellenv works as for everybody:
// name and email are in ~/.gitconfig, there is no profile and no org.

// OrgConfig is one [[orgs]] table: repositories below URL use Email for
// commits.
type OrgConfig struct {
	URL   string `toml:"url"`
	Email string `toml:"email"`
	// Host and Path split URL ("github.com", "acme"); Name is the last part
	// of Path, used in the file name ~/.gitconfig-org-<Name>.
	Host string `toml:"-"`
	Path string `toml:"-"`
	Name string `toml:"-"`
}

// UserConfig is ~/.config/shellenv/config.toml.
type UserConfig struct {
	// Profile adds the files of templates/profiles/<name>/. Empty: none.
	Profile string      `toml:"profile"`
	Orgs    []OrgConfig `toml:"orgs"`
}

func userConfigPath(homeDir string) string {
	return filepath.Join(homeDir, ".config", "shellenv", "config.toml")
}

// loadUserConfig reads the config file. A missing file is no error: it is
// optional.
func loadUserConfig(homeDir string) (UserConfig, error) {
	path := userConfigPath(homeDir)
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return UserConfig{}, nil
	}
	if err != nil {
		return UserConfig{}, err
	}
	return parseUserConfig(data, tildePath(path))
}

// removedKeys are keys of dotfiles' config which shellenv does not have.
var removedKeys = map[string]string{
	"name":           `shellenv keeps your name in ~/.gitconfig: git config --global user.name "Your Name"`,
	"personal_email": "shellenv keeps your email in ~/.gitconfig: git config --global user.email you@example.com",
	"shell":          "shellenv sets up bash only",
}

// orgNameRe: the name becomes part of a file name.
var orgNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// parseUserConfig parses and checks the config. Unknown keys are an error:
// a typo must not be ignored silently.
func parseUserConfig(data []byte, path string) (UserConfig, error) {
	var cfg UserConfig
	md, err := toml.Decode(string(data), &cfg)
	if err != nil {
		return UserConfig{}, fmt.Errorf("could not parse %s: %w", path, err)
	}
	if undecoded := md.Undecoded(); len(undecoded) > 0 {
		var lines []string
		for _, k := range undecoded {
			line := "  " + k.String()
			if hint, ok := removedKeys[k.String()]; ok {
				line += ": " + hint
			}
			lines = append(lines, line)
		}
		return UserConfig{}, fmt.Errorf("unknown key(s) in %s (allowed: profile, [[orgs]] with url and email):\n%s",
			path, strings.Join(lines, "\n"))
	}
	if cfg.Profile != "" && !slices.Contains(availableProfiles(), cfg.Profile) {
		return UserConfig{}, fmt.Errorf("unknown profile %q in %s. Available: %s",
			cfg.Profile, path, strings.Join(availableProfiles(), ", "))
	}
	seen := map[string]string{}
	for i := range cfg.Orgs {
		org := &cfg.Orgs[i]
		u := strings.TrimPrefix(strings.TrimPrefix(org.URL, "https://"), "http://")
		u = strings.Trim(u, "/")
		host, path2, ok := strings.Cut(u, "/")
		if !ok || host == "" || path2 == "" {
			return UserConfig{}, fmt.Errorf("invalid org url %q in %s: use host/organization, for example github.com/your-company", org.URL, path)
		}
		org.Host, org.Path = host, path2
		org.Name = path2[strings.LastIndex(path2, "/")+1:]
		if !orgNameRe.MatchString(org.Name) || strings.ContainsAny(u, " \t\"*?[]\\") {
			return UserConfig{}, fmt.Errorf("invalid org url %q in %s: use host/organization, for example github.com/your-company", org.URL, path)
		}
		if !strings.Contains(org.Email, "@") || strings.ContainsAny(org.Email, " \t\r\n\"#;\\") {
			return UserConfig{}, fmt.Errorf("invalid email %q for org %s in %s", org.Email, org.URL, path)
		}
		// Case-insensitive: so are file names on Windows and macOS.
		if other, dup := seen[strings.ToLower(org.Name)]; dup {
			return UserConfig{}, fmt.Errorf("orgs %s and %s in %s end in the same name %q: shellenv can't tell their files apart", other, org.URL, path, org.Name)
		}
		seen[strings.ToLower(org.Name)] = org.URL
	}
	return cfg, nil
}

// availableProfiles lists the profiles in templates/profiles.
func availableProfiles() []string {
	entries, _ := fs.ReadDir(templatesFS, profilesDir)
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	return names
}
