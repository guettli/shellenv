# Profile "guettli": Thomas Güttler's personal settings (pathadd is defined
# above).
pathadd "$HOME/projects/git-tips/scripts"
pathadd "$HOME/scripts"
export PATH

export K9S_FEATURE_GATE_NODE_SHELL=true
if [ "$TERM_PROGRAM" != "vscode" ]; then
    export EDITOR="vim"
fi

# direnv (from this profile's mise.toml) loads a directory's .envrc. Last, so
# its prompt hook runs after the others.
if [[ $- == *i* ]] && command -v direnv >/dev/null; then
    eval "$(direnv hook bash)"
fi
