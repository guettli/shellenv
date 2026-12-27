package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

type doctor struct {
	problems int
}

func (d *doctor) ok(format string, a ...any) {
	fmt.Printf("✅ "+format+"\n", a...)
}

// warn reports a problem and how to fix it.
func (d *doctor) warn(fix string, format string, a ...any) {
	d.problems++
	fmt.Printf("⚠️  "+format+"\n", a...)
	if fix != "" {
		for _, line := range strings.Split(fix, "\n") {
			fmt.Printf("     %s\n", line)
		}
	}
}

// hint shows advice that is not a problem.
func (d *doctor) hint(fix string, format string, a ...any) {
	fmt.Printf("💡 "+format+"\n", a...)
	for _, line := range strings.Split(fix, "\n") {
		if line != "" {
			fmt.Printf("     %s\n", line)
		}
	}
}

func runDoctor(args []string) int {
	fs := newFlagSet("doctor")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	d := &doctor{}
	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Printf("❌ %v\n", err)
		return 1
	}

	current := getVersion()
	if latest, err := latestVersion(); err != nil {
		d.ok("shellenv %s (could not check for updates: %v)", current, err)
	} else if isNewer(latest, current) {
		d.warn("shellenv update", "shellenv %s is installed, %s is available", current, latest)
	} else {
		d.ok("shellenv %s", current)
	}
	checkInstall(d, homeDir)
	checkDotfiles(d, homeDir)

	cfg, cfgErr := loadUserConfig(homeDir)
	if cfgErr != nil {
		d.warn("Fix "+tildePath(userConfigPath(homeDir))+", see https://guettli.github.io/shellenv/reference/#config-file", "%v", cfgErr)
	}

	checkWindowsHome(d, homeDir)
	checkShell(d)
	checkMise(d, cfg.Profile)
	// With a broken config, apply stops: its advice would not help.
	if cfgErr == nil {
		checkManagedFiles(d, homeDir, cfg)
	}
	checkCompletions(d, homeDir)
	checkGit(d, homeDir, cfg, cfgErr == nil)
	checkClipboard(d)

	return finishDoctor(d)
}

// checkInstall reports a second shellenv: install.sh's copy in ~/.local/bin
// next to mise's. mise does not update it, and it comes first in PATH.
func checkInstall(d *doctor, homeDir string) {
	exe, err := runningProgram()
	if err != nil {
		return
	}
	problem, fix := installScriptLeftover(homeDir, exe)
	if problem != "" {
		d.warn(fix, "%s", problem)
	}
	if installedWith(exe) == shellenvMiseToolGo {
		d.hint(switchToReleaseHint, "mise builds shellenv with Go (%s). The prebuilt release installs faster and needs no Go; to switch:", shellenvMiseToolGo)
	}
}

// checkDotfiles reports what is left of a guettli/dotfiles install: apply
// takes it over.
func checkDotfiles(d *doctor, homeDir string) {
	if left := dotfilesLeftovers(homeDir); len(left) > 0 {
		d.warn("shellenv apply", "dotfiles is still installed (%s). shellenv takes it over", strings.Join(left, ", "))
		return
	}
	if conf := dotfilesMiseConf(homeDir); fileExists(conf) {
		d.warn("rm "+shellPath(conf), "%s (from dotfiles) pins the tools a second time. Move what you need to ~/.config/mise/config.toml", tildePath(conf))
	}
}

// installScriptLeftover returns what to say about ~/.local/bin/shellenv when
// mise installed the running program exe. Empty when there is nothing to say.
func installScriptLeftover(homeDir, exe string) (problem, fix string) {
	if !installedByMise(exe) {
		return "", ""
	}
	local := filepath.Join(homeDir, ".local", "bin", binaryName(runtime.GOOS))
	if _, err := os.Lstat(local); err != nil {
		return "", ""
	}
	return fmt.Sprintf("%s is a second shellenv, from install.sh. mise installs shellenv now; remove it:", tildePath(local)),
		"rm " + shellPath(local)
}

func finishDoctor(d *doctor) int {
	fmt.Println()
	if d.problems == 0 {
		fmt.Println("🎉 Everything looks good.")
		return 0
	}
	fmt.Printf("Found %d problem(s). Run the commands shown above to fix them.\n", d.problems)
	return 1
}

// allowedBash returns a bash that chsh accepts: one listed in /etc/shells.
// The bash on PATH comes first, so a newer Homebrew bash wins when listed.
func allowedBash() string {
	shells, _ := os.ReadFile("/etc/shells")
	listed := map[string]bool{}
	for _, l := range strings.Split(string(shells), "\n") {
		listed[strings.TrimSpace(l)] = true
	}
	candidates := []string{}
	if p, err := exec.LookPath("bash"); err == nil {
		candidates = append(candidates, p)
	}
	candidates = append(candidates, "/opt/homebrew/bin/bash", "/usr/local/bin/bash", "/bin/bash", "/usr/bin/bash")
	for _, c := range candidates {
		if listed[c] && fileExists(c) {
			return c
		}
	}
	if fileExists("/bin/bash") {
		return "/bin/bash"
	}
	return ""
}

func checkShell(d *doctor) {
	checkShellProgram(d)
	// Login shells (ssh, macOS Terminal, Git Bash and MSYS2 terminals) read
	// ~/.bash_profile instead of ~/.bashrc. It must load ~/.bashrc, or the
	// setup is missing there.
	home, _ := os.UserHomeDir()
	if b, err := os.ReadFile(filepath.Join(home, ".bashrc")); err != nil || !hasBashrcBlock(b) && !isLegacyBashrc(b) {
		d.warn("shellenv apply", "~/.bashrc does not load shellenv's settings")
	}
	name, loads := bashLoginFile(home)
	if name == "" {
		d.warn("shellenv apply", "no ~/.bash_profile: login shells (ssh, macOS Terminal, Git Bash) miss the setup")
		return
	}
	if !loads {
		warnBashLoginFile(d, name)
	}
}

// checkShellProgram checks the login shell and bash-completion.
func checkShellProgram(d *doctor) {
	if runtime.GOOS == "windows" {
		checkShellWindows(d)
		return
	}
	login := loginShell()
	checkLoginShell(d, login)
	checkBashCompletion(d, login)
}

func checkLoginShell(d *doctor, login string) {
	if filepath.Base(login) == "bash" {
		d.ok("login shell is %s", login)
		return
	}
	bashPath := allowedBash()
	if bashPath == "" {
		d.warn(installHint("bash"), "bash is not installed")
		return
	}
	d.warn("chsh -s "+bashPath, "your login shell is %q: shellenv sets up bash", login)
}

// bashLoginFile returns the file login shells of bash read (bash reads only
// the first one that exists; "" if none), and whether it loads ~/.bashrc.
func bashLoginFile(homeDir string) (name string, loadsBashrc bool) {
	for _, name := range loginProfiles {
		b, err := os.ReadFile(filepath.Join(homeDir, name))
		if err != nil {
			continue
		}
		return name, bytes.Contains(b, []byte(".bashrc"))
	}
	return "", false
}

// warnBashLoginFile: name is a login file that does not load ~/.bashrc.
func warnBashLoginFile(d *doctor, name string) {
	d.warn("echo '[ -f ~/.bashrc ] && . ~/.bashrc' >> ~/"+name,
		"~/%s does not load ~/.bashrc, so login shells (ssh, macOS Terminal, Git Bash) miss the setup", name)
}

func checkBashCompletion(d *doctor, login string) {
	if runtime.GOOS == "darwin" {
		checkBashCompletionMac(d, login)
		return
	}
	if !fileExists("/usr/share/bash-completion/bash_completion") && !fileExists("/etc/bash_completion") {
		d.warn(installHint("bash-completion"), "bash-completion is not installed: Tab completes only file names")
	}
}

// homebrewPrefixes: Apple Silicon, Intel.
var homebrewPrefixes = []string{"/opt/homebrew", "/usr/local"}

// checkBashCompletionMac: Homebrew has bash-completion (1.x) for the
// system's bash 3.2, and bash-completion@2 for bash 4.2 and newer (Homebrew's
// bash). shellenv's bashrc loads the one that works with its bash.
func checkBashCompletionMac(d *doctor, login string) {
	if filepath.Base(login) != "bash" {
		// The bash chsh will switch to.
		login = allowedBash()
	}
	fix, problem := macBashCompletionFix(login, func(name string) bool {
		for _, prefix := range homebrewPrefixes {
			if fileExists(prefix + "/etc/" + name) {
				return true
			}
		}
		return false
	})
	if problem != "" {
		d.warn(withHomebrew(fix), "%s", problem)
	}
}

// macBashCompletionFix returns the fix and the problem, or "" if the
// bash-completion for the login shell's bash is installed. has reports
// whether a file below Homebrew's etc exists.
func macBashCompletionFix(login string, has func(name string) bool) (fix, problem string) {
	v1 := has("bash_completion")
	v2 := has("profile.d/bash_completion.sh")
	// /bin/bash is 3.2 on every Mac; another bash is Homebrew's (5.x).
	newBash := login != "/bin/bash" && filepath.Base(login) == "bash"
	if v1 || (v2 && newBash) {
		return "", ""
	}
	if v2 {
		return "brew uninstall bash-completion@2 && brew install bash-completion",
			"bash-completion@2 needs bash 4.2 or newer, but your login shell is /bin/bash 3.2: Tab completes only file names"
	}
	if newBash {
		return "brew install bash-completion@2", "bash-completion is not installed: Tab completes only file names"
	}
	return "brew install bash-completion", "bash-completion is not installed: Tab completes only file names"
}

// withHomebrew adds how to install Homebrew to a brew command, if it is
// missing: a new Mac has no Homebrew.
func withHomebrew(fix string) string {
	if homebrewInstalled() {
		return fix
	}
	return "Install Homebrew first: https://brew.sh\n" + fix
}

func homebrewInstalled() bool {
	if _, err := exec.LookPath("brew"); err == nil {
		return true
	}
	for _, prefix := range homebrewPrefixes {
		if fileExists(prefix + "/bin/brew") {
			return true
		}
	}
	return false
}

func installHint(pkg string) string {
	if runtime.GOOS == "darwin" {
		if pkg == "meld" {
			// Meld for macOS is a cask; there is no formula.
			return withHomebrew("brew install --cask meld")
		}
		return withHomebrew("brew install " + pkg)
	}
	if runtime.GOOS == "windows" {
		return windowsInstallHint(pkg)
	}
	switch {
	case fileExists("/usr/bin/apt-get"):
		return "sudo apt-get install " + pkg
	case fileExists("/usr/bin/dnf"):
		return "sudo dnf install " + pkg
	case fileExists("/usr/bin/pacman"):
		return "sudo pacman -S " + pkg
	}
	return "install " + pkg + " with your package manager"
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func checkMise(d *doctor, profile string) {
	if _, err := exec.LookPath("mise"); err != nil {
		d.warn(installMiseFix(), "mise is not installed")
		return
	}
	tools, err := miseTools(profile)
	if err != nil {
		d.warn("", "could not read the tool list: %v", err)
		return
	}
	if problem, fix := miseTooOld(tools); problem != "" {
		d.warn(fix, "%s", problem)
		return
	}
	var missing []string
	for _, tool := range tools {
		if !miseToolInstalled(tool) {
			missing = append(missing, tool.String())
		}
	}
	if len(missing) > 0 {
		d.warn("shellenv apply", "tools missing or outdated: %s", strings.Join(missing, ", "))
	} else {
		d.ok("all %d tools installed", len(tools))
	}
}

// installMiseFix says how to install mise. mise.run has no Windows build.
func installMiseFix() string {
	if runtime.GOOS != "windows" {
		return "curl https://mise.run | sh\nshellenv apply"
	}
	if !isMSYS2() {
		return "winget install jdx.mise   (then open a new terminal from the Start menu)\nshellenv apply"
	}
	// MSYS2 does not inherit the Windows PATH by default, so it would not
	// find the program winget installs. /etc/profile reads MSYS2_PATH_TYPE
	// before ~/.bash_profile, so it must come from the Windows environment.
	return "winget install jdx.mise\n" +
		"setx MSYS2_PATH_TYPE inherit   (MSYS2 then uses the Windows PATH; open a new terminal from the Start menu)\n" +
		"shellenv apply"
}

// checkManagedFiles finds managed files which are missing, edited, or out of
// date compared to this version's templates.
func checkManagedFiles(d *doctor, homeDir string, cfg UserConfig) {
	cacheDir := cacheDirFor(homeDir)
	var missing, edited, outdated, foreign []string
	for _, c := range managedConfigs(homeDir, cfg) {
		dest, err := os.ReadFile(c.Destination)
		if err != nil {
			missing = append(missing, tildePath(c.Destination))
			continue
		}
		rendered, err := renderConfig(c, c.Data)
		if err != nil || bytes.Equal(dest, rendered) {
			continue
		}
		cached, cacheErr := os.ReadFile(cacheFileFor(c, cacheDir))
		switch {
		case cacheErr == nil && bytes.Equal(cached, dest):
			outdated = append(outdated, tildePath(c.Destination))
		case os.IsNotExist(cacheErr) && !c.NoAdopt:
			foreign = append(foreign, tildePath(c.Destination))
		default:
			edited = append(edited, tildePath(c.Destination))
		}
	}
	switch {
	case len(missing) > 0:
		d.warn("shellenv apply", "not installed yet: %s", strings.Join(missing, ", "))
	case len(outdated) > 0:
		d.warn("shellenv apply", "out of date: %s", strings.Join(outdated, ", "))
	}
	if len(edited) > 0 {
		d.warn("shellenv diff   (shows the changes)\nMove your own settings to ~/.bashrc (bash) or ~/.gitconfig (git)",
			"edited by hand, or not written by shellenv (apply will stop): %s", strings.Join(edited, ", "))
	}
	if len(foreign) > 0 {
		d.warn("shellenv apply", "not written by shellenv (apply saves them as a backup, then replaces them): %s", strings.Join(foreign, ", "))
	}
	if len(missing)+len(outdated)+len(edited)+len(foreign) == 0 {
		d.ok("all config files are up to date")
	}
}

func checkGit(d *doctor, homeDir string, cfg UserConfig, cfgOK bool) {
	if _, err := exec.LookPath("git"); err != nil {
		d.warn(installHint("git"), "git is not installed")
		return
	}
	if err := checkXDGConfigHome(homeDir); err != nil {
		d.warn("", "%v", err)
	}
	if !fileExists(filepath.Join(homeDir, ".gitconfig")) {
		d.warn("shellenv apply", "~/.gitconfig is missing: `git config --global` would write into the managed ~/.config/git/config")
	}
	if _, err := exec.LookPath("meld"); err != nil {
		d.warn(installHint("meld"), "meld is not installed: git difftool and git mergetool need it")
	}
	name, email := gitGlobal("user.name"), gitGlobal("user.email")
	if name == "" || email == "" {
		d.warn(identityFix, "git does not know your name and email yet")
	} else {
		d.ok("git commits as %s <%s>", name, email)
	}
	if cfgOK {
		checkOrgs(d, homeDir, cfg.Orgs)
	}
}

// checkOrgs: the [[orgs]] of the config need the block at the end of
// ~/.gitconfig, and a git which knows includeIf "hasconfig:" (2.36).
func checkOrgs(d *doctor, homeDir string, orgs []OrgConfig) {
	path := filepath.Join(homeDir, ".gitconfig")
	current, _ := os.ReadFile(path)
	want, err := gitconfigWithOrgs(current, orgs)
	if err != nil {
		d.warn("", "%v", err)
		return
	}
	if !bytes.Equal(want, current) {
		d.warn("shellenv apply", "the shellenv orgs block in ~/.gitconfig is missing, out of date or not at the end: the work emails of [[orgs]] may not apply")
		return
	}
	if len(orgs) == 0 {
		return
	}
	if !gitAtLeast(gitVersion(), 2, 36) {
		d.warn("Install git 2.36 or newer", "git %s ignores the work emails of [[orgs]]: they need git 2.36 or newer", gitVersion())
		return
	}
	d.ok("work emails for %d org(s) in ~/.gitconfig", len(orgs))
}

func checkClipboard(d *doctor) {
	if runtime.GOOS != "linux" {
		return
	}
	if _, err := exec.LookPath("clip.exe"); err == nil {
		return // WSL: the Windows clipboard
	}
	switch {
	case os.Getenv("WAYLAND_DISPLAY") != "":
		if _, err := exec.LookPath("wl-copy"); err != nil {
			d.warn(installHint("wl-clipboard"), "toClipboard/fromClipboard need wl-clipboard")
		}
	case os.Getenv("DISPLAY") != "":
		if _, err := exec.LookPath("xclip"); err != nil {
			d.warn(installHint("xclip"), "toClipboard/fromClipboard need xclip")
		}
	}
}

// checkCompletions finds kubectl completion files apply has not created yet
// (kubectl installed after the last apply); the shells only source them.
func checkCompletions(d *doctor, homeDir string) {
	if _, err := exec.LookPath("kubectl"); err != nil {
		return
	}
	path := filepath.Join(completionsDir(homeDir), "kubectl.bash")
	if fi, err := os.Stat(path); err != nil || fi.Size() == 0 {
		// apply can only help if kubectl itself works.
		if _, err := kubectlCompletion(); err != nil {
			d.warn("", "kubectl does not work, so `k <Tab>` does not complete: %v", err)
		} else {
			d.warn("shellenv apply", "kubectl completion is missing, so `k <Tab>` does not complete")
		}
		return
	}
	d.ok("kubectl completion is set up")
}

// checkShellWindows: Windows has no login shell (and no chsh). Git Bash and
// MSYS2 run bash.
func checkShellWindows(d *doctor) {
	// From PowerShell, bash may not be on the PATH (Git for Windows only adds
	// Git\cmd), or it is WSL's: neither says anything about Git Bash.
	if windowsNativeShell() {
		d.ok("%s", windowsNativeShellNote)
		return
	}
	if _, err := exec.LookPath("bash"); err != nil {
		d.warn(installHint("bash"), "bash is not installed")
		return
	}
	d.ok("shell: bash in %s", os.Getenv("MSYSTEM"))
	if !bashCompletionInstalledWindows() {
		d.warn(installHint("bash-completion"), "bash-completion is not installed: Tab completes only file names")
	}
}

// bashCompletionInstalledWindows: only MSYS2 has a bash-completion package;
// its /usr/share is a path Go can only reach through cygpath. Git Bash:
// nothing to do.
func bashCompletionInstalledWindows() bool {
	if !isMSYS2() {
		return true
	}
	out, err := exec.Command("cygpath", "-w", "/usr/share/bash-completion/bash_completion").Output()
	return err != nil || fileExists(strings.TrimSpace(string(out)))
}

// isMSYS2 reports whether shellenv runs in an MSYS2 shell. Both Git Bash and
// MSYS2 set MSYSTEM (both may say MINGW64), but only MSYS2 has its package
// manager pacman in its root. A pacman elsewhere on PATH (C:\msys64\usr\bin
// in Git Bash) does not count.
func isMSYS2() bool {
	if runtime.GOOS != "windows" || os.Getenv("MSYSTEM") == "" {
		return false
	}
	out, err := exec.Command("cygpath", "-w", "/usr/bin/pacman.exe").Output()
	return err == nil && fileExists(strings.TrimSpace(string(out)))
}

// checkWindowsHome: shellenv writes below the Windows home (%USERPROFILE%).
// MSYS2 starts bash with HOME=/home/<user> (db_home: cygwin), which then never
// reads those files. The MSYS2 runtime passes HOME to shellenv as a Windows
// path (C:\msys64\home\<user>). Git Bash uses the Windows home.
func checkWindowsHome(d *doctor, homeDir string) {
	if runtime.GOOS != "windows" || os.Getenv("HOME") == "" {
		return
	}
	home := wrongWindowsHome(homeDir)
	if home == "" {
		d.ok("HOME is %s, where shellenv writes", homeDir)
		return
	}
	d.warn(windowsHomeFix(homeDir), "HOME is %s, but shellenv writes to %s: your shell does not read the files shellenv writes", home, homeDir)
}

// wrongWindowsHome returns $HOME on Windows if it is not homeDir, the
// directory shellenv writes to; else "".
func wrongWindowsHome(homeDir string) string {
	home := os.Getenv("HOME")
	if runtime.GOOS != "windows" || home == "" || samePath(home, homeDir) {
		return ""
	}
	return home
}

// windowsHomeFix: the db_home setting exists only in MSYS2; Git Bash gets
// another HOME e.g. from HOMEDRIVE/HOMEPATH, setx HOME fixes both.
func windowsHomeFix(homeDir string) string {
	setx := "setx HOME \"" + homeDir + "\""
	copyOld := "Copy what you need from the old HOME (.ssh, .bash_history, ...) to " + homeDir + "."
	if !isMSYS2() {
		return "Make the Windows home your HOME, then open a new terminal:\n    " + setx + "\n" + copyOld
	}
	return "MSYS2: make the Windows home your HOME, then open a new terminal:\n" +
		"    sed -i 's/^db_home:.*/db_home: windows/' /etc/nsswitch.conf\n" +
		"or: " + setx + "\n" + copyOld
}

// windowsNativeShell reports whether shellenv runs in PowerShell or cmd, not
// in Git Bash or MSYS2 (they set MSYSTEM). shellenv doesn't configure those.
func windowsNativeShell() bool {
	return runtime.GOOS == "windows" && os.Getenv("MSYSTEM") == ""
}

const windowsNativeShellNote = "shellenv sets up bash, not PowerShell or cmd: use it in Git Bash or an MSYS2 terminal"

// samePath compares Windows paths: case-insensitive, / or \.
func samePath(a, b string) bool {
	clean := func(p string) string {
		return strings.TrimRight(strings.ToLower(strings.ReplaceAll(p, `\`, "/")), "/")
	}
	return clean(a) == clean(b)
}

// shellPath writes a path for a command the user runs in bash: Git Bash
// and MSYS2 take C:/Users/me, but C:\Users\me loses its backslashes.
func shellPath(p string) string {
	if runtime.GOOS == "windows" {
		return filepath.ToSlash(p)
	}
	return p
}

func windowsInstallHint(pkg string) string {
	switch pkg {
	case "git", "bash":
		// Git for Windows brings bash (Git Bash). It reads
		// ~/.config/git/config below the Windows home, like the native
		// tools do; MSYS2's git uses the MSYS2 HOME.
		return "winget install Git.Git"
	case "meld":
		return "winget install Meld.Meld"
	}
	if isMSYS2() {
		return "pacman -S " + pkg + "   (MSYS2)"
	}
	return "install " + pkg + " (MSYS2: pacman -S " + pkg + ")"
}
