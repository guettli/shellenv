#!/bin/sh
# End to end test on a fresh machine (CI runs it in Ubuntu and Fedora
# containers, on macOS, and on Windows in Git Bash and MSYS2).
# Linux, macOS: SHELLENV_BINARY is a built shellenv binary, install.sh
# installs it.
# Windows: install.sh does not run there. Like the README says, mise installs
# shellenv: SHELLENV_REF is the commit (pushed to GitHub), mise builds it
# with Go. mise.exe must be on PATH (like after `winget install jdx.mise`).
# E2E_LOGIN_SHELL: the user's login shell, if it is not bash (zsh on a new
# Mac): shellenv sets up bash and says how to switch.
# E2E_CONFIG=profile-org: with ~/.config/shellenv/config.toml (profile
# guettli and an org).
set -eux

rc="$HOME/.bashrc"
cd "$(dirname "$0")/.."

printf '# my old rc file\nalias old=yes\n' >"$rc"
# A file of the user which shellenv replaces: it goes to the backup.
mkdir -p "$HOME/.config"
printf '# my starship\n' >"$HOME/.config/starship.toml"
config=
if [ "${E2E_CONFIG:-}" = profile-org ]; then
    config=1
    mkdir -p "$HOME/.config/shellenv"
    cat >"$HOME/.config/shellenv/config.toml" <<'EOF'
profile = "guettli"

[[orgs]]
url = "github.com/acme"
email = "me@acme.example"
EOF
fi

# A new terminal starts with this PATH: no ~/.local/bin or mise shims, the
# bashrc adds them (on Windows mise.exe is on it, like after winget).
term_path=$PATH
# macOS Terminal, Git Bash and MSYS2 terminals start login shells: they read
# ~/.bash_profile.
newshell="-ic"
mac=
windows=
case "$(uname -s)" in
Darwin) mac=1 ;;
MINGW* | MSYS*) windows=1 ;;
esac
if [ -n "$mac$windows" ]; then newshell="-lic"; fi

# Fresh install, non-interactive. git knows the identity already, so apply
# does not ask.
git config --global user.name "CI User"
git config --global user.email ci@example.com
if [ -n "$windows" ]; then
    : "${SHELLENV_REF:?set SHELLENV_REF to a commit pushed to GitHub}"
    # install.sh says how to install on Windows instead.
    if sh ./install.sh </dev/null >"$HOME/install.log" 2>&1; then exit 1; fi
    grep -q 'winget install jdx.mise' "$HOME/install.log"
    mise use -g go "go:github.com/guettli/shellenv@$SHELLENV_REF"
    mise exec -- shellenv apply </dev/null >"$HOME/install.log" 2>&1 || { cat "$HOME/install.log"; exit 1; }
    # Like a new terminal, where the bashrc activates mise.
    shims="$(cygpath -u "$LOCALAPPDATA")/mise/shims"
    export PATH="$shims:$PATH"
else
    : "${SHELLENV_BINARY:?set SHELLENV_BINARY to a built shellenv binary}"
    SHELLENV_BINARY="$SHELLENV_BINARY" sh ./install.sh </dev/null >"$HOME/install.log" 2>&1 || { cat "$HOME/install.log"; exit 1; }
fi
cat "$HOME/install.log"
export PATH="$HOME/.local/bin:$PATH"
# Git Bash and MSYS2: no advice for PowerShell users.
if grep PowerShell "$HOME/install.log"; then exit 1; fi

# Another login shell: apply says how to switch to bash, else it says nothing.
if [ -n "${E2E_LOGIN_SHELL:-}" ]; then
    grep -q "Your login shell is .*$E2E_LOGIN_SHELL" "$HOME/install.log"
    grep -q 'chsh -s /.*/bash$' "$HOME/install.log"
    shellenv doctor | grep -q 'chsh -s /.*/bash$'
fi
if [ -z "${E2E_LOGIN_SHELL:-}" ] && grep chsh "$HOME/install.log"; then exit 1; fi

# ~/.bashrc stays the user's file: shellenv only adds its block.
grep -q 'alias old=yes' "$rc"
test "$(grep -c '>>> shellenv >>>' "$rc")" = 1
test -f "$HOME/.config/shellenv/bashrc"
# A fresh home has no login file: apply created one that loads ~/.bashrc.
if [ -n "$mac$windows" ]; then grep -q 'Created by shellenv' "$HOME/.bash_profile"; fi
# The user's file went to the backup. On Windows the drive is a directory
# there: C:\Users\me -> backup/C/Users/me.
starship="$HOME/.config/starship.toml"
if [ -n "$windows" ]; then starship=/$(cygpath -m "$starship" | sed 's/://'); fi
grep -q '# my starship' "$HOME/.local/state/shellenv/backup$starship"
if [ -n "$windows" ]; then
    # No tmux on Windows, so no config for it.
    test ! -e "$HOME/.tmux.conf"
else
    test -f "$HOME/.tmux.conf"
fi

# The new interactive shell has the tools.
tools="shellenv starship atuin fzf micro rg fd prek betterleaks gh"
# From mise's activation (installs/), not from the runner's Homebrew on macOS.
PATH=$term_path bash "$newshell" "command -v $tools && alias ll && command -v starship | grep -q /installs/" </dev/null
# They run (a binary built for a newer glibc fails here).
for t in $tools; do PATH=$term_path bash "$newshell" "$t --version" </dev/null >/dev/null || { echo "$t does not run"; exit 1; }; done
# ... and starship (the prompt) and atuin (Ctrl-R) are set up in it, not only
# on PATH: their init exports these (not inherited from this shell).
PATH=$term_path env -u STARSHIP_SHELL -u ATUIN_SESSION -u ATUIN_SHLVL \
    bash "$newshell" 'test -n "$STARSHIP_SHELL" && test -n "$ATUIN_SESSION"' </dev/null

# A second apply changes nothing.
shellenv apply </dev/null >"$HOME/apply2.log" 2>&1 || { cat "$HOME/apply2.log"; exit 1; }
cat "$HOME/apply2.log"
# (Generated completions may come only now: the first kubectl start can take
# longer than apply waits, e.g. on a fresh Windows runner.)
if grep '✅ Applied\|✅ Added\|✅ Updated\|✅ Removed\|is yours\|fixed mode\|🗑' "$HOME/apply2.log" | grep -v completions; then exit 1; fi

# diff shows nothing to change after apply.
shellenv diff >"$HOME/diff.log" 2>&1 || { cat "$HOME/diff.log"; exit 1; }
if grep -v completion "$HOME/diff.log" | grep -q '^--- \|^[+~] \|would '; then cat "$HOME/diff.log"; exit 1; fi

# An installer appends to ~/.bashrc: apply leaves it alone.
echo 'export FROM_INSTALLER=1' >>"$rc"
shellenv apply </dev/null
grep -q FROM_INSTALLER "$rc"
test "$(grep -c '>>> shellenv >>>' "$rc")" = 1
test "$(PATH=$term_path bash "$newshell" 'echo $FROM_INSTALLER' </dev/null 2>/dev/null | tail -n1)" = 1

# The identity stayed in ~/.gitconfig, the managed file has the hooks.
test "$(git config user.email)" = ci@example.com
grep -q ci@example.com "$HOME/.gitconfig"
if git config --file "$HOME/.config/git/config" user.email; then exit 1; fi
grep -q hooksPath "$HOME/.config/git/config"

# The global hook blocks a secret, in a repository without any hook config.
repo="$HOME/leak"
git init -q "$repo"
# A random GitHub token (generated, so this file itself has no secret).
printf 'token = "ghp_%s"\n' "$(head -c 300 /dev/urandom | LC_ALL=C tr -dc 'A-Za-z0-9' | head -c 36)" >"$repo/config.txt"
git -C "$repo" add config.txt
# Not in a shell set up by shellenv (VS Code's commit button, a GUI client):
# the hook finds betterleaks through mise's shims.
if PATH=$term_path git -C "$repo" commit -q -m leak </dev/null >"$HOME/leak.log" 2>&1; then
    cat "$HOME/leak.log"
    echo "commit with a secret was not blocked"
    exit 1
fi
cat "$HOME/leak.log"
grep -q 'betterleaks found a secret' "$HOME/leak.log"

# The repository's own hooks still run (passthrough hook, and pre-commit
# without a prek config).
git -C "$repo" reset -q
rm "$repo/config.txt"
for hook in pre-commit commit-msg; do
    printf '#!/bin/sh\necho ran >"$(git rev-parse --git-dir)/%s.ran"\n' "$hook" >"$repo/.git/hooks/$hook"
    chmod +x "$repo/.git/hooks/$hook"
done
echo hello >"$repo/hello.txt"
git -C "$repo" add hello.txt
PATH=$term_path bash "$newshell" "git -C '$repo' commit -q -m hello" </dev/null
test -f "$repo/.git/pre-commit.ran"
test -f "$repo/.git/commit-msg.ran"

if [ -n "$config" ]; then
    # Profile guettli: direnv (a tool of the profile) is hooked into the new
    # shell, and its files are there.
    PATH=$term_path bash "$newshell" 'command -v direnv | grep -q /installs/ && declare -F _direnv_hook' </dev/null
    grep -q '^\[direnv\]' "$HOME/.config/starship.toml"
    grep -q hide_env_diff "$HOME/.config/direnv/direnv.toml"
    grep -q conflict-overview "$HOME/.config/git/config"
    # The org: its repositories commit with the work email, others not.
    test "$(git -C "$repo" config user.email)" = ci@example.com
    git -C "$repo" remote add origin git@github.com:acme/project.git
    test "$(git -C "$repo" config user.email)" = me@acme.example
    git -C "$repo" remote set-url origin https://github.com/acme/project
    test "$(git -C "$repo" config user.email)" = me@acme.example
    git -C "$repo" remote remove origin
fi
if [ -z "$config" ] && grep direnv "$HOME/.config/starship.toml" "$HOME/.config/shellenv/bashrc"; then exit 1; fi

shellenv doctor >"$HOME/doctor.log" 2>&1 || true
cat "$HOME/doctor.log"
# doctor recognizes shellenv's mise config in the path mise reports (on
# Windows with other slashes or case).
if grep 'tools missing' "$HOME/doctor.log"; then exit 1; fi
if [ -n "$windows" ]; then
    grep -q 'where shellenv writes' "$HOME/doctor.log"
    # No Unix-only advice.
    if grep -E 'chsh|apt-get|dnf |brew |sudo|getent|mise\.run' "$HOME/doctor.log"; then exit 1; fi
fi
if [ -n "$config" ]; then
    grep -q 'work emails for 1 org' "$HOME/doctor.log"
    # Without the org, apply removes its file and the block in ~/.gitconfig.
    printf 'profile = "guettli"\n' >"$HOME/.config/shellenv/config.toml"
    shellenv apply </dev/null
    test ! -e "$HOME/.gitconfig-org-acme"
    if grep -q 'shellenv orgs' "$HOME/.gitconfig"; then exit 1; fi
fi
shellenv tips >/dev/null

# Uninstall removes the block and shellenv's files, the rest stays.
shellenv uninstall --yes
grep -q 'alias old=yes' "$rc"
grep -q FROM_INSTALLER "$rc"
if grep -q 'shellenv' "$rc"; then exit 1; fi
grep -q '# my starship' "$HOME/.config/starship.toml"
test ! -e "$HOME/.config/shellenv/bashrc"
test ! -e "$HOME/.config/git/config"
if [ -n "$config" ]; then
    test ! -e "$HOME/.config/direnv/direnv.toml"
    test ! -e "$HOME/.config/mise/conf.d/shellenv-profile.toml"
    # The config is the user's file.
    test -f "$HOME/.config/shellenv/config.toml"
fi
# ... and the ~/.bash_profile apply created.
if [ -n "$mac$windows" ]; then test ! -e "$HOME/.bash_profile"; fi
echo "e2e OK"
