# shellenv

A shell environment for Linux and WSL, for vibe-coding fun or boring automation. Tool and docs.

**Docs: <https://guettli.github.io/shellenv/>**

shellenv is for people in operations who want to start with the command line, git and
automation. One command sets up bash with good tools. The docs explain the basics, short,
with links to the upstream docs for the details.

```bash
curl -fsSL https://raw.githubusercontent.com/guettli/shellenv/main/install.sh | sh
```

Then open a new terminal and run `shellenv tips` and `shellenv doctor`.

Do you use [mise](https://mise.jdx.dev/) already? Then you can install shellenv with it instead:

```bash
mise use -g github:guettli/shellenv
mise exec -- shellenv apply
```

`shellenv update` updates shellenv with mise when mise installed it, otherwise it downloads the
release.

You get [Starship](https://starship.rs/) (prompt), [Atuin](https://atuin.sh/) (Ctrl-R),
[fzf](https://github.com/junegunn/fzf), [ripgrep](https://github.com/BurntSushi/ripgrep),
[fd](https://github.com/sharkdp/fd), [gh](https://cli.github.com/),
[micro](https://micro-editor.github.io/),
[tmux](https://github.com/tmux/tmux), [prek](https://prek.j178.dev) and
[betterleaks](https://github.com/betterleaks/betterleaks), all installed and pinned with
[mise](https://mise.jdx.dev/). Every commit is checked for secrets.

It changes only your user account. It needs no root, and `shellenv uninstall` undoes it.

## Docs

The guide is at **<https://guettli.github.io/shellenv/>**. Start with
[VS Code](https://guettli.github.io/shellenv/vscode/), then read the pages in order. Each one is
short.

## Contributing

Want to improve shellenv itself? See [DEVELOPING.md](DEVELOPING.md). You don't need it to use
shellenv.
