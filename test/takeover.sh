#!/bin/sh
# End to end test: shellenv takes over a machine set up with guettli/dotfiles.
# CI runs it in an Ubuntu container and on macOS, in a fresh HOME.
# SHELLENV_BINARY is a built shellenv binary; DOTFILES_VERSION the dotfiles
# release to start from (the last one before it switched to shellenv).
set -eux

: "${SHELLENV_BINARY:?set SHELLENV_BINARY to a built shellenv binary}"
: "${DOTFILES_VERSION:?set DOTFILES_VERSION, for example 0.1.32}"
cd "$(dirname "$0")/.."
rc="$HOME/.bashrc"
term_path=$PATH
newshell="-ic"
if [ "$(uname -s)" = Darwin ]; then newshell="-lic"; fi

# The user's own files: dotfiles backs up ~/.bashrc and loads the local ones.
printf '# my old rc file\nalias old=yes\n' >"$rc"
mkdir -p "$HOME/.config/shell" "$HOME/.config/dotfiles"
echo 'export FROM_LOCAL_SH=1' >"$HOME/.config/shell/local.sh"
echo 'export FROM_BASHRC_LOCAL=1' >"$HOME/.bashrc.local"
cat >"$HOME/.config/dotfiles/config.toml" <<'EOF'
name = "Dot User"
personal_email = "dot@example.com"
profile = "guettli"

[[orgs]]
url = "github.com/acme"
email = "dot@acme.example"
EOF

# dotfiles, installed like its README says.
curl -fsSL https://mise.run | sh
export PATH="$HOME/.local/bin:$PATH"
mise use -g "github:guettli/dotfiles@$DOTFILES_VERSION"
mise exec -- dotfiles apply </dev/null
grep -q 'Managed by dotfiles' "$rc"
test -f "$HOME/.config/shell/common.sh"
test -f "$HOME/.config/mise/conf.d/dotfiles.toml"
test -f "$HOME/.gitconfig-org-acme"
# dotfiles keeps the identity in ~/.config/git/config, not in ~/.gitconfig.
if git config --file "$HOME/.gitconfig" user.name; then exit 1; fi
test "$(cd "$HOME" && git config user.name)" = "Dot User"
"$SHELLENV_BINARY" doctor >"$HOME/doctor0.log" 2>&1 || true
grep -q 'dotfiles is still installed' "$HOME/doctor0.log"

# diff shows the takeover and changes nothing (mise's own caches aside).
snapshot() {
    find "$HOME" \( -path "$HOME/.cache" -o -path "$HOME/.local/share/mise" -o -path "$HOME/.local/state/mise" \) -prune \
        -o -type f ! -name '*.log' ! -name '*.snap' -print | sort | xargs cksum
}
snapshot >"$HOME/before.snap"
"$SHELLENV_BINARY" diff >"$HOME/diff0.log" 2>&1 || { cat "$HOME/diff0.log"; exit 1; }
cat "$HOME/diff0.log"
grep -q 'would remove the dotfiles program' "$HOME/diff0.log"
grep -q 'would create ~/.config/shellenv/config.toml' "$HOME/diff0.log"
snapshot >"$HOME/after.snap"
diff "$HOME/before.snap" "$HOME/after.snap"

# shellenv: install.sh runs apply.
SHELLENV_BINARY="$SHELLENV_BINARY" sh ./install.sh </dev/null >"$HOME/install.log" 2>&1 || { cat "$HOME/install.log"; exit 1; }
cat "$HOME/install.log"
grep -q 'Took over from dotfiles' "$HOME/install.log"

# dotfiles is gone: its program, files, config and state.
test "$(mise ls github:guettli/dotfiles -J | tr -d ' \n')" = "[]"
if PATH=$term_path bash "$newshell" 'command -v dotfiles' </dev/null; then exit 1; fi
for f in .config/shell/common.sh .config/shell/profile.sh .config/mise/conf.d/dotfiles.toml \
    .config/git/profile .config/dotfiles .local/state/dotfiles/installed_cache .cache/dotfiles; do
    if [ -e "$HOME/$f" ]; then echo "~/$f is still there"; exit 1; fi
done
# dotfiles' config is in shellenv's backup.
grep -rq 'Dot User' "$HOME/.local/state/shellenv/backup"

# ~/.bashrc is the user's again, with the shellenv block on top.
head -n1 "$rc" | grep -q '>>> shellenv >>>'
grep -q 'alias old=yes' "$rc"
if grep -q dotfiles "$rc"; then exit 1; fi

# The config was imported: profile and org in shellenv's config, the
# identity in ~/.gitconfig.
grep -q 'profile = "guettli"' "$HOME/.config/shellenv/config.toml"
grep -q 'github.com/acme' "$HOME/.config/shellenv/config.toml"
test "$(git config --file "$HOME/.gitconfig" user.name)" = "Dot User"
test "$(git config --file "$HOME/.gitconfig" user.email)" = dot@example.com
repo="$HOME/repo"
git init -q "$repo"
test "$(git -C "$repo" config user.email)" = dot@example.com
git -C "$repo" remote add origin git@github.com:acme/project.git
test "$(git -C "$repo" config user.email)" = dot@acme.example

# A new shell has the tools, the profile and the user's local files.
tools="shellenv starship atuin fzf micro rg fd prek betterleaks direnv"
PATH=$term_path bash "$newshell" "command -v $tools && alias ll && declare -F _direnv_hook" </dev/null
test "$(PATH=$term_path bash "$newshell" 'echo $FROM_LOCAL_SH$FROM_BASHRC_LOCAL' </dev/null 2>/dev/null | tail -n1)" = 11

# A second apply changes nothing and finds no dotfiles.
export PATH="$HOME/.local/bin:$PATH"
shellenv apply </dev/null >"$HOME/apply2.log" 2>&1 || { cat "$HOME/apply2.log"; exit 1; }
cat "$HOME/apply2.log"
if grep '✅ Applied\|✅ Added\|✅ Created\|✅ Set\|is yours\|🗑\|dotfiles' "$HOME/apply2.log" | grep -v completions; then exit 1; fi

shellenv doctor >"$HOME/doctor.log" 2>&1 || true
cat "$HOME/doctor.log"
if grep 'dotfiles\|tools missing\|edited by hand\|not written by shellenv\|not installed yet' "$HOME/doctor.log"; then exit 1; fi
echo "takeover e2e OK"
