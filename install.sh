#!/bin/sh
# Install shellenv: a shell environment for Linux, macOS and WSL. On native
# Windows (Git Bash, MSYS2) mise installs it, see the README.
#
#   curl -fsSL https://raw.githubusercontent.com/guettli/shellenv/main/install.sh | sh
#
# It installs the shellenv program to ~/.local/bin, installs mise
# (https://mise.jdx.dev) if missing, and runs `shellenv apply`. apply asks for
# your name and email for git, if git does not know them yet.
set -eu

# Native Windows (Git Bash, MSYS2): mise installs shellenv there.
windows_hint() {
    cat >&2 <<'EOF2'
❌ install.sh does not run on Windows. Install with winget and mise instead.
In PowerShell:

    winget install Git.Git
    winget install jdx.mise

Then open a new Git Bash from the Start menu and run:

    mise use -g github:guettli/shellenv
    mise exec -- shellenv apply

MSYS2 instead of Git Bash? See https://github.com/guettli/shellenv#windows
EOF2
    exit 1
}

# Everything is in main, so a partly downloaded script does nothing.
main() {
    repo="https://github.com/guettli/shellenv"
    bin_dir="${SHELLENV_BIN_DIR:-$HOME/.local/bin}"

    say() { printf '%s\n' "$*"; }
    die() { printf '❌ %s\n' "$*" >&2; exit 1; }

    os=$(uname -s | tr '[:upper:]' '[:lower:]')
    case "$os" in
    linux | darwin) ;;
    mingw* | msys*) windows_hint ;;
    *) die "unsupported operating system: $os" ;;
    esac

    for cmd in curl tar git; do
        command -v "$cmd" >/dev/null 2>&1 || die "$cmd is needed. Install it first, for example: sudo apt-get install $cmd"
    done
    arch=$(uname -m)
    case "$arch" in
    x86_64 | amd64) arch=amd64 ;;
    aarch64 | arm64) arch=arm64 ;;
    *) die "unsupported CPU: $arch" ;;
    esac

    tmp=$(mktemp -d)
    trap 'rm -rf "$tmp"' EXIT

    if [ -n "${SHELLENV_BINARY:-}" ]; then
        # For testing: use a locally built binary.
        cp "$SHELLENV_BINARY" "$tmp/shellenv"
    else
        # Resolve the latest release once, so the archive and its checksum
        # come from the same release, even if a new one appears meanwhile.
        tag=$(curl -fsS -o /dev/null -w '%{redirect_url}' "$repo/releases/latest")
        tag=${tag##*/}
        case "$tag" in
        v*) ;;
        *) die "could not find the latest release of shellenv" ;;
        esac
        archive="shellenv_${os}_${arch}.tar.gz"
        say "⬇️  Downloading $archive ($tag)"
        curl -fsSL -o "$tmp/$archive" "$repo/releases/download/$tag/$archive"
        curl -fsSL -o "$tmp/checksums.txt" "$repo/releases/download/$tag/checksums.txt"
        (
            cd "$tmp"
            grep " $archive\$" checksums.txt >"$archive.sha256" || die "$archive is not in checksums.txt"
            if command -v sha256sum >/dev/null 2>&1; then
                sha256sum -c --quiet "$archive.sha256"
            else
                shasum -a 256 -c --quiet "$archive.sha256"
            fi
        ) || die "checksum of $archive does not match"
        tar -xzf "$tmp/$archive" -C "$tmp" shellenv
    fi

    mkdir -p "$bin_dir"
    cp "$tmp/shellenv" "$bin_dir/shellenv.new"
    chmod 755 "$bin_dir/shellenv.new"
    mv "$bin_dir/shellenv.new" "$bin_dir/shellenv"
    say "✅ Installed $bin_dir/shellenv"

    case ":$PATH:" in
    *":$bin_dir:"*) bin_on_path=yes ;;
    *) bin_on_path=no ;;
    esac
    export PATH="$bin_dir:$HOME/.local/bin:$PATH"

    if ! command -v mise >/dev/null 2>&1; then
        say "⬇️  Installing mise (https://mise.jdx.dev)"
        curl -fsSL https://mise.run | sh
    fi

    # apply asks for the git name and email on the terminal, also when this
    # script is piped into sh (then stdin is the script, not the keyboard).
    if (: </dev/tty) 2>/dev/null; then
        shellenv apply </dev/tty
    else
        shellenv apply
    fi

    # Another login shell (zsh on a new Mac): apply said how to switch to bash.
    case "${SHELL:-/bin/bash}" in
    */bash)
        if [ "$bin_on_path" = no ]; then
            say "Note: open a new terminal: $bin_dir is on PATH there (set by shellenv's bashrc)."
        fi
        ;;
    esac
}

main "$@"
