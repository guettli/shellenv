# shellenv reference

## Commands

| Command | What it does |
| --- | --- |
| `shellenv diff` | Show what `apply` would change |
| `shellenv apply` | Install the tools and write the config files |
| `shellenv doctor` | Check the setup and show how to fix problems |
| `shellenv tips` | Show what your shell can do |
| `shellenv update` | Update shellenv itself, then apply |
| `shellenv uninstall` | Remove the managed files and restore the ones from before. The tools mise installed stay; `mise prune` removes them |
| `shellenv version` | Print the version |

## Your own settings

Most files that shellenv manages start with `# DO NOT EDIT`. If you edit one, the next `apply`
stops and shows you the diff. Put your own settings here instead:

| File | For |
| --- | --- |
| `~/.bashrc` | Your aliases, exports, functions. shellenv only adds one block that loads `~/.config/shellenv/bashrc` |
| `~/.gitconfig` | Your git settings. They win over the managed ones |
| `~/.config/mise/config.toml` | Your own tools (`mise use -g <tool>`) |

Need more on your `PATH`, for example `~/go/bin` for `go install`? Add
`export PATH="$HOME/go/bin:$PATH"` to `~/.bashrc`.

The block is at the top. Your lines below it win over shellenv's settings. Installers
like conda or sdkman append lines to `~/.bashrc`, too. That is fine: shellenv leaves them
alone.

Other files that were there before shellenv are moved to `~/.local/state/shellenv/backup/`.
`shellenv uninstall` restores them, and removes the block from `~/.bashrc`.

## Tools

All tools are installed with [mise](mise.md), in pinned versions. `shellenv update` brings new
ones.

| Tool | Purpose |
| --- | --- |
| [mise](https://mise.jdx.dev/) | Installs and updates all the tools below |
| [Starship](https://starship.rs/) | The [prompt](prompt.md) |
| [Atuin](https://docs.atuin.sh/) | Ctrl-R: search your shell history. It stays on your machine unless you run `atuin login` |
| [fzf](https://github.com/junegunn/fzf) | Fuzzy search: `**<Tab>` |
| [micro](https://micro-editor.github.io/) | Simple terminal editor, the default `$EDITOR` (in VS Code's terminal: VS Code) |
| [bat](https://github.com/sharkdp/bat) | `cat` with colors |
| [ripgrep](https://github.com/BurntSushi/ripgrep) | `rg`: search text |
| [fd](https://github.com/sharkdp/fd) | Find files |
| [prek](https://prek.j178.dev/) | Runs the git hooks of a repository |
| [betterleaks](https://github.com/betterleaks/betterleaks) | Finds secrets before you commit them |
| [gh](https://cli.github.com/) | The GitHub CLI: pull requests, CI status, see [forges](git.md#forges) |
| [tmux](additional-tools.md#tmux) | Keeps programs running after you close the terminal |

If `kubectl` is installed (shellenv does not install it), `apply` caches its completion, so
`kubectl <Tab>` and the short alias `k <Tab>` complete. Run `shellenv apply` again after you
install or upgrade kubectl.

## Git

shellenv manages `~/.config/git/config`: the global hooks, `main` as the default branch,
`push.autoSetupRemote`, and [meld](git.md#meld) for `git difftool` and `git mergetool`. `~/.gitconfig` is yours, and
its settings win.

The global hooks are in `~/.config/git/hooks`. On every commit they run
[betterleaks](prek.md#betterleaks), then [prek](prek.md) if the repository has a
`prek.toml` or `.pre-commit-config.yaml`. Without such a config, the repository's own
`.git/hooks/pre-commit` runs instead, if there is one. The other hooks (`commit-msg`,
`pre-push`, `post-checkout`, `post-receive`, ...) run the repository's own hook in
`.git/hooks`. Without one, the git-lfs hooks run git-lfs, if it is installed.

## Source

[github.com/guettli/shellenv](https://github.com/guettli/shellenv). Issues and pull requests
are welcome.
