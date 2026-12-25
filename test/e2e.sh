#!/bin/sh
# End to end test on a fresh machine (CI runs it in Ubuntu and Fedora
# containers and on macOS). Needs SHELLENV_BINARY: a built shellenv binary.
# E2E_LOGIN_SHELL: the user's login shell, if it is not bash (zsh on a new
# Mac): shellenv sets up bash and says how to switch.
set -eux

: "${SHELLENV_BINARY:?set SHELLENV_BINARY to a built shellenv binary}"
rc="$HOME/.bashrc"
cd "$(dirname "$0")/.."

printf '# my old rc file\nalias old=yes\n' >"$rc"

# A new terminal starts with this PATH: no ~/.local/bin or mise shims, the
# bashrc adds them.
term_path=$PATH
# macOS Terminal starts login shells: they read ~/.bash_profile.
newshell="-ic"
mac=
if [ "$(uname)" = Darwin ]; then
    mac=1
    newshell="-lic"
fi

# Fresh install, non-interactive. git knows the identity already, so apply
# does not ask.
git config --global user.name "CI User"
git config --global user.email ci@example.com
SHELLENV_BINARY="$SHELLENV_BINARY" sh ./install.sh </dev/null >"$HOME/install.log" 2>&1 || { cat "$HOME/install.log"; exit 1; }
cat "$HOME/install.log"
export PATH="$HOME/.local/bin:$PATH"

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
if [ -n "$mac" ]; then grep -q 'Created by shellenv' "$HOME/.bash_profile"; fi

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
if grep -q '✅ Applied\|✅ Added\|is yours' "$HOME/apply2.log"; then exit 1; fi

# diff shows nothing to change after apply.
shellenv diff >"$HOME/diff.log" 2>&1 || { cat "$HOME/diff.log"; exit 1; }
if grep -q '^--- \|^[+~] \|would ' "$HOME/diff.log"; then cat "$HOME/diff.log"; exit 1; fi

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
if PATH=$term_path bash "$newshell" "git -C '$repo' commit -q -m leak" </dev/null >"$HOME/leak.log" 2>&1; then
    cat "$HOME/leak.log"
    echo "commit with a secret was not blocked"
    exit 1
fi
cat "$HOME/leak.log"
grep -q 'betterleaks found a secret' "$HOME/leak.log"

shellenv doctor || true
shellenv tips >/dev/null

# Uninstall removes the block and shellenv's files, the rest stays.
shellenv uninstall --yes
grep -q 'alias old=yes' "$rc"
grep -q FROM_INSTALLER "$rc"
if grep -q 'shellenv' "$rc"; then exit 1; fi
test ! -e "$HOME/.config/shellenv/bashrc"
test ! -e "$HOME/.config/git/config"
# ... and the ~/.bash_profile apply created.
if [ -n "$mac" ]; then test ! -e "$HOME/.bash_profile"; fi
echo "e2e OK"
