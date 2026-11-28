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

You get [Starship](https://starship.rs/) (prompt), [Atuin](https://atuin.sh/) (Ctrl-R),
[fzf](https://github.com/junegunn/fzf), [zoxide](https://github.com/ajeetdsouza/zoxide),
[ripgrep](https://github.com/BurntSushi/ripgrep), [fd](https://github.com/sharkdp/fd),
[bat](https://github.com/sharkdp/bat), [gh](https://cli.github.com/),
[micro](https://micro-editor.github.io/), [tealdeer](https://github.com/tealdeer-rs/tealdeer),
[tmux](https://github.com/tmux/tmux), [prek](https://prek.j178.dev) and
[betterleaks](https://github.com/betterleaks/betterleaks), all installed and pinned with
[mise](https://mise.jdx.dev/). Every commit is checked for secrets.

It changes only your user account. It needs no root, and `shellenv uninstall` undoes it.

## Docs

The guide is at **<https://guettli.github.io/shellenv/>**. Start with
[Setup](https://guettli.github.io/shellenv/setup/), then read the pages in order. Each one is
short.

## Contributing

Want to improve shellenv itself? See [DEVELOPING.md](DEVELOPING.md). You don't need it to use
shellenv.
