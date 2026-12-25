package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// A profile (templates/profiles/<name>/) adds personal settings. Its files
// either extend one of shellenv's files (appended to the template) or are
// files of their own.

const profilesDir = "templates/profiles"

// profileExtends: profile file -> the template it is appended to.
var profileExtends = map[string]string{
	"shell.sh":      shellenvBashrcSource,
	"gitconfig":     gitConfigSource,
	"starship.toml": starshipSource,
}

// profileOwnFile is where a profile file of its own goes, or "".
func profileOwnFile(homeDir, name string) string {
	switch name {
	case "mise.toml":
		// mise reads every file in conf.d. Not appended to shellenv.toml: a
		// second [tools] table would be invalid TOML.
		return filepath.Join(homeDir, ".config", "mise", "conf.d", "shellenv-profile.toml")
	case "direnv.toml":
		return filepath.Join(homeDir, ".config", "direnv", "direnv.toml")
	}
	return ""
}

// profileFiles lists the file names of a profile.
func profileFiles(profile string) []string {
	if profile == "" {
		return nil
	}
	entries, err := fs.ReadDir(templatesFS, profilesDir+"/"+profile)
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	return names
}

// addProfile appends the profile's extensions to the configs and returns
// its files of their own.
func addProfile(homeDir, profile string, configs []Config) []Config {
	var own []Config
	for _, name := range profileFiles(profile) {
		src := profilesDir + "/" + profile + "/" + name
		if base, ok := profileExtends[name]; ok {
			for i := range configs {
				if configs[i].Source == base {
					configs[i].Extra = src
				}
			}
			continue
		}
		if dest := profileOwnFile(homeDir, name); dest != "" {
			own = append(own, Config{Source: src, Destination: dest})
		}
	}
	return own
}

const orgSource = "templates/git/gitconfig-org"

// orgConfig is ~/.gitconfig-org-<name>, with the org's email.
func orgConfig(homeDir string, org OrgConfig) Config {
	return Config{
		Source:      orgSource,
		CacheKey:    orgSource + "-" + org.Name,
		Destination: filepath.Join(homeDir, ".gitconfig-org-"+org.Name),
		Data:        struct{ Email string }{org.Email},
	}
}

// droppedConfigs are the profile and org files which an earlier apply wrote
// (the cache knows them) but the config no longer asks for. apply and
// uninstall remove them like retiredConfigs.
func droppedConfigs(homeDir, cacheDir string, cfg UserConfig, managed []Config) []Config {
	isManaged := map[string]bool{}
	for _, c := range managed {
		isManaged[c.Destination] = true
	}
	var dropped []Config
	profiles, _ := os.ReadDir(filepath.Join(cacheDir, filepath.FromSlash(profilesDir)))
	for _, p := range profiles {
		files, _ := os.ReadDir(filepath.Join(cacheDir, filepath.FromSlash(profilesDir), p.Name()))
		for _, f := range files {
			dest := profileOwnFile(homeDir, f.Name())
			// Keep the current profile's files, unless the repo dropped the file
			// from the profile.
			if dest == "" || (p.Name() == cfg.Profile && slices.Contains(profileFiles(p.Name()), f.Name())) {
				continue
			}
			c := Config{Source: profilesDir + "/" + p.Name() + "/" + f.Name(), Destination: dest}
			c.Forget = isManaged[dest]
			dropped = append(dropped, c)
		}
	}
	keep := map[string]bool{}
	for _, o := range cfg.Orgs {
		// Lower case: on Windows and macOS, acme and Acme are the same file.
		keep[strings.ToLower(o.Name)] = true
	}
	orgs, _ := filepath.Glob(filepath.Join(cacheDir, filepath.FromSlash(orgSource)) + "-*")
	for _, m := range orgs {
		name := strings.TrimPrefix(filepath.Base(m), filepath.Base(orgSource)+"-")
		if keep[strings.ToLower(name)] {
			continue
		}
		dropped = append(dropped, orgConfig(homeDir, OrgConfig{Name: name}))
	}
	return dropped
}

// The block in ~/.gitconfig for [[orgs]]. Not in the managed
// ~/.config/git/config: git reads ~/.gitconfig after it, so the user.email
// there would win. The block must come after user.email, so it is kept at
// the end.
const (
	orgsBlockStart = "# >>> shellenv orgs >>>"
	orgsBlockEnd   = "# <<< shellenv orgs <<<"
)

func orgsBlock(orgs []OrgConfig) string {
	var b strings.Builder
	b.WriteString(orgsBlockStart + "\n")
	b.WriteString("# Added by shellenv for the [[orgs]] in ~/.config/shellenv/config.toml: the\n")
	b.WriteString("# email for the repositories of each organization. It stays at the end, after\n")
	b.WriteString("# user.email, so it wins.\n")
	for _, o := range orgs {
		for _, pattern := range []string{
			"*@" + o.Host + ":" + o.Path + "/**",   // git@github.com:acme/repo
			o.Host + ":" + o.Path + "/**",          // github.com:acme/repo (host from ~/.ssh/config)
			"*://" + o.Host + "/" + o.Path + "/**", // https://github.com/acme/repo
			"*://*@" + o.Host + "/" + o.Path + "/**",
		} {
			fmt.Fprintf(&b, "[includeIf \"hasconfig:remote.*.url:%s\"]\n    path = ~/.gitconfig-org-%s\n", pattern, o.Name)
		}
	}
	b.WriteString(orgsBlockEnd + "\n")
	return b.String()
}

// gitconfigWithOrgs returns the ~/.gitconfig content with the orgs block at
// the end (or without a block if there are no orgs).
func gitconfigWithOrgs(current []byte, orgs []OrgConfig) ([]byte, error) {
	start, end := bytes.Index(current, []byte(orgsBlockStart)), bytes.Index(current, []byte(orgsBlockEnd))
	if bytes.Count(current, []byte(orgsBlockStart)) > 1 || bytes.Count(current, []byte(orgsBlockEnd)) > 1 || (start < 0) != (end < 0) || end < start {
		return nil, fmt.Errorf("the shellenv orgs block in ~/.gitconfig is broken (one of the lines %q and %q is missing). Delete what is left of it, then run apply again", orgsBlockStart, orgsBlockEnd)
	}
	base, hadBlock := cutMarked(current, orgsBlockStart, orgsBlockEnd)
	if !hadBlock && len(orgs) == 0 {
		return current, nil
	}
	base = bytes.TrimRight(base, "\n")
	if len(base) > 0 {
		base = append(base, '\n')
	}
	if len(orgs) == 0 {
		return base, nil
	}
	if len(base) > 0 {
		base = append(base, '\n')
	}
	return append(base, orgsBlock(orgs)...), nil
}

func hasMarker(b []byte, marker string) bool {
	return bytes.Contains(b, []byte(marker))
}

// ensureOrgsBlock writes the orgs block to ~/.gitconfig.
func ensureOrgsBlock(path string, orgs []OrgConfig, command string) error {
	info, err := os.Lstat(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if err == nil && info.Mode()&os.ModeSymlink != 0 {
		b, _ := os.ReadFile(path)
		want, err := gitconfigWithOrgs(b, orgs)
		if err != nil || bytes.Equal(want, b) {
			return err
		}
		if len(orgs) == 0 {
			fmt.Printf("⚠️  ~/.gitconfig is a symlink. Remove the shellenv orgs block from it yourself\n")
			return nil
		}
		fmt.Printf("⚠️  ~/.gitconfig is a symlink. Put this block at its end yourself:\n%s", orgsBlock(orgs))
		return nil
	}
	current, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	want, err := gitconfigWithOrgs(current, orgs)
	if err != nil {
		return err
	}
	if bytes.Equal(want, current) {
		return nil
	}
	action, done := "update the shellenv orgs block in", "Updated the shellenv orgs block in"
	switch {
	case len(orgs) == 0:
		action, done = "remove the shellenv orgs block from", "Removed the shellenv orgs block from"
	case !hasMarker(current, orgsBlockStart):
		action, done = "add the shellenv orgs block (work emails) to", "Added the shellenv orgs block (work emails) to"
	}
	if command != "apply" {
		fmt.Printf("~  would %s %s\n", action, tildePath(path))
		return nil
	}
	mode := os.FileMode(0644)
	if info != nil {
		mode = info.Mode().Perm()
	}
	if err := writeFileAtomic(path, want, mode); err != nil {
		return err
	}
	fmt.Printf("✅ %s %s\n", done, tildePath(path))
	return nil
}
