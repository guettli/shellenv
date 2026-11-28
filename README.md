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
[bat](https://github.com/sharkdp/bat), [eza](https://github.com/eza-community/eza),
[micro](https://micro-editor.github.io/), [tealdeer](https://github.com/tealdeer-rs/tealdeer),
[tmux](https://github.com/tmux/tmux), [prek](https://prek.j178.dev) and
[betterleaks](https://github.com/betterleaks/betterleaks), all installed and pinned with
[mise](https://mise.jdx.dev/). Every commit is checked for secrets.

It changes only your user account. It needs no root, and `shellenv uninstall` undoes it.

## Developing

A small Go program embeds the files in [`templates/`](templates) with `go:embed`.

```bash
git clone git@github.com:guettli/shellenv.git
cd shellenv
go test ./...
go run . diff
go run . apply
```

- `test/e2e.sh` installs everything into a fresh machine. CI runs it in Ubuntu and Fedora
  containers and on macOS.
- The docs are in [`docs/`](docs) ([MkDocs Material](https://squidfunk.github.io/mkdocs-material/)).
  Preview them with `uvx --from mkdocs-material mkdocs serve`.
- Every push to main that changes the program is released: it gets the next patch version and
  [GoReleaser](https://goreleaser.com/) builds the binaries. Push a `v*` tag yourself for a
  minor or major version.
- [Renovate](renovate.json5) bumps the pinned tool versions weekly, 14 days after a release.
