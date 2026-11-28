# Your own settings belong in ~/.bashrc.local. shellenv never touches that
# file. Lines which installers (conda, sdkman, ...) append to this file are
# moved to ~/.bashrc.local by the next `shellenv apply`.

# System wide settings (Fedora, RHEL. Debian and Ubuntu read
# /etc/bash.bashrc without help.)
if [ -f /etc/bashrc ]; then
    source /etc/bashrc
fi

pathadd() {
    # Prepend a directory to PATH, unless it is there already.
    case ":$PATH:" in
    *":$1:"*) ;;
    *) PATH="$1:$PATH" ;;
    esac
}
pathadd "$HOME/go/bin"
pathadd "$HOME/bin"
pathadd "$HOME/.local/share/mise/shims"
pathadd "$HOME/.local/bin"
export PATH

# A beginner friendly editor (Ctrl-S saves, Ctrl-Q quits). In the VS Code
# terminal, git opens VS Code. Set EDITOR in ~/.bashrc.local to use
# something else.
if [ "$TERM_PROGRAM" = "vscode" ]; then
    export EDITOR="code --wait"
elif command -v micro >/dev/null; then
    export EDITOR="micro"
else
    export EDITOR="nano"
fi
export LESS="-Ri"
export RIPGREP_CONFIG_PATH="$HOME/.config/ripgrep/ripgreprc"
# Same config location on macOS as on Linux.
export TEALDEER_CONFIG_DIR="$HOME/.config/tealdeer"

if [[ $- == *i* ]]; then
    # Bash completion (from the system package: apt install bash-completion)
    if ! declare -F _init_completion >/dev/null; then
        if [ -f /usr/share/bash-completion/bash_completion ]; then
            source /usr/share/bash-completion/bash_completion
        elif [ -f /etc/bash_completion ]; then
            source /etc/bash_completion
        fi
    fi

    # Keep the history of all open terminals; Atuin (Ctrl-R) searches it.
    shopt -s histappend checkwinsize
    HISTSIZE=10000
    HISTFILESIZE=20000
    HISTCONTROL=ignoreboth

    if command -v atuin >/dev/null; then
        eval "$(atuin init bash --disable-up-arrow)"
    fi
    if command -v starship >/dev/null; then
        eval "$(starship init bash)"
    fi
    # mise puts the tools of a project's mise.toml on PATH and loads its
    # [env] (for example `_.file = ".env"`) when you cd into the project.
    if command -v mise >/dev/null; then
        eval "$(mise activate bash)"
    fi
    # `z foo` jumps to the most used directory matching "foo".
    if command -v zoxide >/dev/null; then
        eval "$(zoxide init bash)"
    fi

    if command -v fzf >/dev/null; then
        eval "$(fzf --bash)"

        # `fzf --bash` binds Ctrl-R to fzf's own history search, overwriting
        # Atuin's binding. Atuin is the better history search, so hand Ctrl-R
        # back to it (atuin-bind is defined by `atuin init bash`).
        if declare -F atuin-bind >/dev/null; then
            atuin-bind -m emacs '\C-r' atuin-search-emacs
            atuin-bind -m vi-insert '\C-r' atuin-search-viins
        fi

        # Previews for `**<TAB>` completion
        _fzf_comprun() {
            local command=$1
            shift

            case "$command" in
                cd) if command -v eza >/dev/null; then
                        fzf --preview 'eza --tree --color=always {} | head -200' "$@"
                    else
                        fzf --preview 'ls -la {}' "$@"
                    fi ;;
                export | unset) fzf --preview "eval 'echo \$'{}" "$@" ;;
                ssh) fzf --preview 'dig {}' "$@" ;;
                *) fzf --preview 'bat -n --color=always {}' "$@" ;;
            esac
        }
    fi

    # Aliases
    if ls --color=auto -d . >/dev/null 2>&1; then
        alias ls="ls --color=auto"
    fi
    alias ll="ls -alF"
    alias la="ls -A"
    alias grep="grep --color=auto"
    alias k="kubectl"

    # kubectl completion, loaded eagerly: the `k` alias is completed by
    # __start_kubectl, and bash-completion's lazy loader never loads kubectl's
    # script for `k`. Generating it is slow (~150ms), so source the copy that
    # `shellenv apply` caches. Missing (kubectl installed after the last
    # apply)? `shellenv doctor` says so; `shellenv apply` creates it.
    if [[ -s "$HOME/.cache/shellenv/completions/kubectl.bash" ]] && command -v kubectl >/dev/null; then
        source "$HOME/.cache/shellenv/completions/kubectl.bash"
        complete -o default -F __start_kubectl k
    fi

    # Copy to / paste from the clipboard: `cat file | toClipboard`
    toClipboard() {
        if command -v clip.exe >/dev/null; then
            clip.exe # WSL: the Windows clipboard
        elif [ -n "$WAYLAND_DISPLAY" ] && command -v wl-copy >/dev/null; then
            wl-copy
        elif command -v xclip >/dev/null; then
            xclip -sel clip
        elif command -v pbcopy >/dev/null; then
            pbcopy
        else
            echo "toClipboard: install wl-clipboard (Wayland) or xclip (X11)" >&2
            return 1
        fi
    }
    fromClipboard() {
        if command -v powershell.exe >/dev/null; then
            powershell.exe -NoProfile -Command Get-Clipboard | tr -d '\r'
        elif [ -n "$WAYLAND_DISPLAY" ] && command -v wl-paste >/dev/null; then
            wl-paste
        elif command -v xclip >/dev/null; then
            xclip -sel clip -out
        elif command -v pbpaste >/dev/null; then
            pbpaste
        else
            echo "fromClipboard: install wl-clipboard (Wayland) or xclip (X11)" >&2
            return 1
        fi
    }

    # Interactive Tab Menu
    bind 'set show-all-if-ambiguous on'
    bind 'set menu-complete-display-prefix on'
    bind 'set colored-stats on'
    bind 'TAB:menu-complete'
    bind '"\e[Z": menu-complete-backward' # Shift-Tab cycles backward

    # Smart Matching
    bind 'set completion-ignore-case on' # Ignore case
    bind 'set mark-directories on'       # Add / to directories
    bind 'set visible-stats on'          # Append file type indicators
fi

# Your own settings (not managed by shellenv).
if [ -f "$HOME/.bashrc.local" ]; then
    source "$HOME/.bashrc.local"
fi
