#!/bin/sh
# End to end test on a fresh machine (CI runs it in Ubuntu and Fedora
# containers and on macOS). Needs SHELLENV_BINARY: a built shellenv binary.
set -eux

: "${SHELLENV_BINARY:?set SHELLENV_BINARY to a built shellenv binary}"
rc="$HOME/.bashrc"
cd "$(dirname "$0")/.."

printf '# my old rc file\nalias old=yes\n' >"$rc"

# Fresh install, non-interactive. git knows the identity already, so apply
# does not ask.
git config --global user.name "CI User"
git config --global user.email ci@example.com
SHELLENV_BINARY="$SHELLENV_BINARY" sh ./install.sh </dev/null
export PATH="$HOME/.local/bin:$PATH"

grep -q 'alias old=yes' "$HOME/.local/state/shellenv/backup$rc"

# The new interactive shell has the tools (eza has no macOS builds).
tools="starship atuin zoxide fzf bat micro rg fd tldr prek betterleaks"
if [ "$(uname)" = Linux ]; then tools="$tools eza"; fi
bash -ic "command -v $tools && type z && alias ll" </dev/null

# A second apply changes nothing.
shellenv apply </dev/null >"$HOME/apply2.log" 2>&1 || { cat "$HOME/apply2.log"; exit 1; }
cat "$HOME/apply2.log"
if grep -q '✅ Applied' "$HOME/apply2.log"; then exit 1; fi

# An installer appends to ~/.bashrc: apply moves it to ~/.bashrc.local.
echo 'export FROM_INSTALLER=1' >>"$rc"
shellenv apply </dev/null
grep -q FROM_INSTALLER "$rc.local"
if grep -q FROM_INSTALLER "$rc"; then exit 1; fi
test "$(bash -ic 'echo $FROM_INSTALLER' </dev/null 2>/dev/null | tail -n1)" = 1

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
if bash -ic "git -C '$repo' commit -q -m leak" </dev/null >"$HOME/leak.log" 2>&1; then
    cat "$HOME/leak.log"
    echo "commit with a secret was not blocked"
    exit 1
fi
cat "$HOME/leak.log"
grep -q 'betterleaks found a secret' "$HOME/leak.log"

shellenv doctor || true
shellenv tips >/dev/null

# Uninstall restores the old rc file.
shellenv uninstall --yes
grep -q 'alias old=yes' "$rc"
test ! -e "$HOME/.config/git/config"
echo "e2e OK"
