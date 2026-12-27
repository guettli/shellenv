package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"

	"golang.org/x/term"
)

// version is set by goreleaser (-ldflags "-X main.version=...").
var version = ""

func getVersion() string {
	if version != "" {
		return version
	}
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return bi.Main.Version
	}
	return "dev"
}

const usage = `shellenv: a shell environment for Linux, macOS and Windows (WSL, Git Bash, MSYS2).

Usage:
  shellenv diff       Show what apply would change
  shellenv apply      Install the tools and write the config files
  shellenv doctor     Check the setup and show how to fix problems
  shellenv tips       Show what the new shell can do
  shellenv update     Update shellenv itself, then apply
  shellenv uninstall  Remove the managed files and restore the ones from before
  shellenv version    Print the version

Run "shellenv <command> -h" for the options of a command.
Docs: https://guettli.github.io/shellenv/
`

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		fmt.Print(usage)
		return 1
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "apply", "diff":
		return runApplyOrDiff(cmd, rest)
	case "doctor":
		return runDoctor(rest)
	case "tips":
		fmt.Print(tipsText)
		return 0
	case "update":
		return runUpdate(rest)
	case "uninstall":
		return runUninstall(rest)
	case "version", "--version":
		fmt.Println(getVersion())
		return 0
	case "help", "-h", "--help":
		fmt.Print(usage)
		return 0
	default:
		fmt.Printf("Unknown command: %s\n\n", cmd)
		fmt.Print(usage)
		return 1
	}
}

// isTerminal reports whether f is an interactive terminal.
func isTerminal(f *os.File) bool {
	return term.IsTerminal(int(f.Fd()))
}

func newFlagSet(name string) *flag.FlagSet {
	fs := flag.NewFlagSet("shellenv "+name, flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	return fs
}

func runApplyOrDiff(command string, args []string) int {
	fs := newFlagSet(command)
	force := fs.Bool("force", false, "overwrite files with local modifications (the old version is backed up)")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Printf("Failed to get home directory: %v\n", err)
		return 1
	}

	if command == "apply" {
		fmt.Println("🚀 Applying shellenv...")
	} else {
		fmt.Println("🔍 Diffing shellenv...")
	}

	cacheDir := cacheDirFor(homeDir)
	// A machine set up with guettli/dotfiles: its profile and orgs become
	// shellenv's config (dotfiles.go).
	dotfiles := newTakeover(homeDir, cacheDir, command)
	imported := dotfiles.importConfig()

	// The optional config: a broken one stops apply before it writes
	// anything.
	cfg, err := loadUserConfig(homeDir)
	if err != nil {
		fmt.Printf("❌ %v\n", err)
		return 1
	}
	if imported != nil {
		cfg = *imported // diff: what apply would import
	}

	hasErrors := false

	gitConfigOK := true
	if err := checkXDGConfigHome(homeDir); err != nil {
		fmt.Printf("❌ %v\n", err)
		hasErrors = true
		gitConfigOK = false
	}

	managed := managedConfigs(homeDir, cfg)
	// Before shellenv writes its files: dotfiles' unchanged ones go, so
	// shellenv does not back them up as the user's.
	if err := dotfiles.takeFiles(managed); err != nil {
		fmt.Printf("❌ Taking over from dotfiles: %v\n", err)
		hasErrors = true
		dotfiles.keepConfig = true
	}
	for _, config := range managed {
		if dotfiles.skip[config.Destination] {
			fmt.Printf("⚠️  not written: %s (taking it over from dotfiles failed, see above)\n", tildePath(config.Destination))
			if config.Source == gitConfigSource {
				gitConfigOK = false
			}
			continue
		}
		if config.Source == gitConfigSource && !gitConfigOK {
			continue
		}
		if err := processConfig(config, config.Data, cacheDir, command, *force); err != nil {
			fmt.Printf("❌ Error processing %s: %v\n", config.Destination, err)
			hasErrors = true
			if config.Source == gitConfigSource {
				gitConfigOK = false
			}
		}
	}

	if err := ensureBashrc(homeDir, cacheDir, command); err != nil {
		fmt.Printf("❌ ~/.bashrc: %v\n", err)
		hasErrors = true
	}
	if err := ensureBashProfile(homeDir, command); err != nil {
		fmt.Printf("❌ %v\n", err)
		hasErrors = true
	}

	retired := append(retiredConfigs(homeDir), droppedConfigs(homeDir, cacheDir, cfg, managed)...)
	if err := removeRetired(cacheDir, command, retired); err != nil {
		fmt.Printf("❌ %v\n", err)
		hasErrors = true
	}

	// ~/.gitconfig must exist before `git config --global` writes the
	// identity, or git would write it into the managed ~/.config/git/config.
	if gitConfigOK {
		if err := ensureUserGitconfig(filepath.Join(homeDir, ".gitconfig"), command); err != nil {
			fmt.Printf("❌ %v\n", err)
			hasErrors = true
		} else if err := ensureGitIdentity(os.Stdin, os.Stdout, isTerminal(os.Stdin), command, dotfiles.identity); err != nil {
			fmt.Printf("❌ %v\n", err)
			hasErrors = true
		}
		// After the identity: `git config --global user.email` may append
		// a [user] section, and the orgs block must come after it.
		if err := ensureOrgsBlock(filepath.Join(homeDir, ".gitconfig"), cfg.Orgs, command); err != nil {
			fmt.Printf("❌ %v\n", err)
			hasErrors = true
		}
	}

	ensureCompletions(homeDir, command)

	if err := dotfiles.finish(); err != nil {
		fmt.Printf("❌ Taking over from dotfiles: %v\n", err)
		hasErrors = true
	}
	if dotfiles.failed {
		hasErrors = true
	}

	// Tools are declared in ~/.config/mise/conf.d/shellenv.toml (deployed
	// above). mise decides what is missing and installs it. A failed install
	// is an error: with pinned versions, a pin without a download would
	// otherwise fail silently.
	if err := runMise(command, cfg.Profile); err != nil {
		if command == "apply" {
			fmt.Printf("❌ %v\n", err)
			hasErrors = true
		} else {
			fmt.Printf("⚠️ %v\n", err)
		}
	}

	if hasErrors {
		fmt.Println("⚠️ Finished with errors.")
		return 1
	}

	if command == "diff" {
		fmt.Println("🎉 Diff complete!")
		return 0
	}
	fmt.Println("🎉 Apply complete!")
	fmt.Println()
	if home := wrongWindowsHome(homeDir); home != "" {
		(&doctor{}).warn(windowsHomeFix(homeDir), "HOME is %s, but shellenv wrote to %s: your shell won't read the files", home, homeDir)
		fmt.Println()
	}
	// E.g. Homebrew's installer tells bash users to create a ~/.bash_profile
	// with only `brew shellenv`: then a new macOS Terminal has none of the
	// setup, and shellenv isn't even on the PATH there to say so.
	if name, loads := bashLoginFile(homeDir); name != "" && !loads {
		warnBashLoginFile(&doctor{}, name)
		fmt.Println()
	}
	printLoginShellHint()
	if windowsNativeShell() {
		fmt.Printf("ℹ️  %s.\n\n", windowsNativeShellNote)
	}
	fmt.Println("Open a new terminal to use it. Then:")
	fmt.Println("   shellenv tips     what the new shell can do")
	fmt.Println("   shellenv doctor   check the setup")
	if latest, err := latestVersion(); err == nil && isNewer(latest, getVersion()) {
		fmt.Printf("\n⬆️  shellenv %s is available (you have %s). Run: shellenv update\n", latest, getVersion())
	}
	return 0
}

// printLoginShellHint: a new Mac starts zsh, the setup is for bash. Windows
// has no login shell (and no chsh): Git Bash and MSYS2 run bash.
func printLoginShellHint() {
	if runtime.GOOS == "windows" {
		return
	}
	login := loginShell()
	if login == "" || filepath.Base(login) == "bash" {
		return
	}
	bashPath := allowedBash()
	if bashPath == "" {
		return
	}
	fmt.Printf("ℹ️  Your login shell is %s, but shellenv sets up bash. Make bash your login shell:\n", login)
	fmt.Printf("     chsh -s %s\n\n", bashPath)
}

func cacheDirFor(homeDir string) string {
	return filepath.Join(homeDir, ".local", "state", "shellenv", "installed_cache")
}

// passthroughHooks are the client-side git hooks besides pre-commit and
// prepare-commit-msg. core.hooksPath would hide the repository's own ones.
var passthroughHooks = []string{
	"applypatch-msg", "pre-applypatch", "post-applypatch", "pre-merge-commit",
	"commit-msg", "post-commit", "pre-rebase", "post-checkout", "post-merge",
	"pre-push", "pre-auto-gc", "post-rewrite", "sendemail-validate",
	// Server side, when this machine receives pushes. Not push-to-checkout
	// (its presence alone changes updateInstead), proc-receive or
	// reference-transaction (runs on every ref update).
	"pre-receive", "update", "post-receive", "post-update",
}

// managedConfigs lists every file shellenv writes, for the user's config
// (profile, orgs).
func managedConfigs(homeDir string, cfg UserConfig) []Config {
	data := TemplateData{Home: homeDir}
	configs := []Config{
		{
			// Base tools live in a file shellenv owns; `mise install` (run
			// by apply) installs them. The user's own tools go in
			// ~/.config/mise/config.toml via `mise use -g`, which shellenv
			// never touches.
			Source:      "templates/mise/shellenv.toml",
			Destination: miseConfigPath(homeDir),
		},
		{
			Source:      shellenvBashrcSource,
			Destination: shellenvBashrcPath(homeDir),
			EditHint:    "~/.bashrc (it is yours; shellenv only adds one block)",
		},
		{
			Source:      starshipSource,
			Destination: filepath.Join(homeDir, ".config", "starship.toml"),
		},
		{
			Source:      "templates/atuin/config.toml",
			Destination: filepath.Join(homeDir, ".config", "atuin", "config.toml"),
		},
		{
			Source:      "templates/ripgrep/ripgreprc",
			Destination: filepath.Join(homeDir, ".config", "ripgrep", "ripgreprc"),
			NoHeader:    true,
		},
		{
			// Git reads ~/.config/git/config AND ~/.gitconfig (the latter
			// wins). shellenv owns the first; ~/.gitconfig belongs to the
			// user (name, email) and to tools like `gh auth setup-git`.
			Source:      gitConfigSource,
			Destination: filepath.Join(homeDir, ".config", "git", "config"),
			// git itself writes --global settings here if ~/.gitconfig is
			// missing: such a file holds the user's settings, don't
			// overwrite it silently.
			NoAdopt: true,
		},
		{
			Source:      "templates/git/hooks/prepare-commit-msg",
			Destination: filepath.Join(homeDir, ".config", "git", "hooks", "prepare-commit-msg"),
			Mode:        0755,
		},
		{
			Source:      "templates/git/hooks/pre-commit",
			Destination: filepath.Join(homeDir, ".config", "git", "hooks", "pre-commit"),
			Mode:        0755,
		},
	}
	// No tmux on Windows (templates/mise/shellenv.toml installs it only on
	// Linux and macOS), so no config for it either.
	if runtime.GOOS != "windows" {
		configs = append(configs, tmuxConfig(homeDir))
	}
	// The other client-side hooks only pass on to the repository's own hook.
	for _, name := range passthroughHooks {
		configs = append(configs, Config{
			Source:      "templates/git/hooks/passthrough",
			Destination: filepath.Join(homeDir, ".config", "git", "hooks", name),
			Mode:        0755,
			CacheKey:    "templates/git/hooks/" + name,
			// A global hook of the user's own: stop instead of replacing
			// it silently.
			NoAdopt: true,
		})
	}
	configs = append(configs, addProfile(homeDir, cfg.Profile, configs)...)
	for i := range configs {
		configs[i].Data = data
	}
	for _, org := range cfg.Orgs {
		configs = append(configs, orgConfig(homeDir, org))
	}
	return configs
}

const starshipSource = "templates/starship/starship.toml"

func tmuxConfig(homeDir string) Config {
	return Config{
		Source:      "templates/tmux/tmux.conf",
		Destination: filepath.Join(homeDir, ".tmux.conf"),
	}
}

// tildePath shortens a path below the home directory to ~/...
func tildePath(path string) string {
	home, err := os.UserHomeDir()
	if err == nil && strings.HasPrefix(path, home+string(filepath.Separator)) {
		return "~" + path[len(home):]
	}
	return path
}

// prompt asks a question on out and reads one line from in. An empty answer
// returns def.
func prompt(in *bufio.Reader, out io.Writer, question, def string) (string, error) {
	if def != "" {
		fmt.Fprintf(out, "%s [%s]: ", question, def)
	} else {
		fmt.Fprintf(out, "%s: ", question)
	}
	line, err := in.ReadString('\n')
	if err != nil && (err != io.EOF || line == "") {
		return "", fmt.Errorf("no answer (stdin closed)")
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return def, nil
	}
	return line, nil
}

// retiredConfigs are files that older shellenv versions managed. apply and
// uninstall remove them, but only if they are unchanged since shellenv wrote
// them (the cache still has that version). Their templates are gone.
// droppedConfigs (profile, orgs) are handled the same way.
func retiredConfigs(homeDir string) []Config {
	configs := []Config{
		{
			Source:      "templates/tealdeer/config.toml",
			Destination: filepath.Join(homeDir, ".config", "tealdeer", "config.toml"),
		},
	}
	if runtime.GOOS == "windows" {
		// Versions before native Windows support wrote ~/.tmux.conf there
		// too. Its template still exists (Linux, macOS).
		configs = append(configs, tmuxConfig(homeDir))
	}
	return configs
}

func removeRetired(cacheDir, command string, configs []Config) error {
	for _, c := range configs {
		cacheFile := cacheFileFor(c, cacheDir)
		if c.Forget {
			if command == "apply" {
				if err := os.Remove(cacheFile); err != nil && !os.IsNotExist(err) {
					return err
				}
			}
			continue
		}
		cached, err := os.ReadFile(cacheFile)
		if os.IsNotExist(err) {
			continue // shellenv never wrote it, or forgot it already
		} else if err != nil {
			return err
		}
		dest := c.Destination
		current, err := os.ReadFile(dest)
		exists := err == nil
		if err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("%s: %w", tildePath(dest), err)
		}
		unchanged := exists && bytes.Equal(current, cached)

		if command != "apply" {
			switch {
			case unchanged:
				fmt.Printf("🗑  would remove %s (no longer used)\n", tildePath(dest))
			case exists:
				fmt.Printf("   would keep %s (edited by hand, no longer used)\n", tildePath(dest))
			}
			continue
		}

		if unchanged {
			if err := os.Remove(dest); err != nil {
				return err
			}
			fmt.Printf("🗑  removed %s (no longer used)\n", tildePath(dest))
			exists = false
		} else if exists {
			fmt.Printf("   kept %s (edited by hand, no longer used by shellenv)\n", tildePath(dest))
		}
		if !exists {
			bak := backupPath(cacheDir, dest)
			if _, err := os.Lstat(bak); err == nil {
				if err := os.Rename(bak, dest); err != nil {
					return err
				}
				fmt.Printf("↩️  restored %s\n", tildePath(dest))
			}
		}
		// Forget the file, so the next apply does not report it again.
		if err := os.Remove(cacheFile); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}
