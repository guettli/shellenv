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
| `~/.config/shellenv/config.toml` | Optional: a work email per organization, see [Config file](#config-file) |

Need more on your `PATH`, for example `~/go/bin` for `go install`? Add
`export PATH="$HOME/go/bin:$PATH"` to `~/.bashrc`.

The block is at the top. Your lines below it win over shellenv's settings. Installers
like conda or sdkman append lines to `~/.bashrc`, too. That is fine: shellenv leaves them
alone.

Other files that were there before shellenv are moved to `~/.local/state/shellenv/backup/`.
`shellenv uninstall` restores them, and removes the shellenv blocks from `~/.bashrc` and
`~/.gitconfig`.

## Config file

You don't need one. Without it, shellenv works as described here. Your name and email stay in
`~/.gitconfig`.

`~/.config/shellenv/config.toml` is optional. Write it with any editor, then run
`shellenv apply`:

```toml
# Optional: personal settings from templates/profiles/<name>/ in the shellenv repository.
# profile = "guettli"

# One [[orgs]] table per organization on a git forge. Repositories whose remote URL
# is below url (SSH or HTTPS) use email for commits.
[[orgs]]
url   = "github.com/your-company"
email = "you@your-company.com"
```

| Key | What it does |
| --- | --- |
| `profile` | Adds the settings of a profile in [`templates/profiles`](https://github.com/guettli/shellenv/tree/main/templates/profiles). `guettli` holds Thomas's personal settings: you probably don't want them |
| `[[orgs]]` | `url` is the host and the organization (or group), not a repository. `email` is your work email there. Needs git 2.36 or newer |

Other keys are an error, so a typo does not go unnoticed. For each org, `apply` writes
`~/.gitconfig-org-<name>` with the email, and a block marked `shellenv orgs` at the end of
`~/.gitconfig`. It loads that file for the repositories of the org. It must stay at the end:
the `user.email` above it would win otherwise. If something ends up below it,
`shellenv doctor` warns and `shellenv apply` moves the block back to the end.

Remove an org or the profile from the file, and the next `apply` removes its files.
`shellenv uninstall` keeps the config file.

## Coming from dotfiles?

shellenv is the successor of [guettli/dotfiles](https://github.com/guettli/dotfiles). Since
dotfiles v0.1.33, `dotfiles apply` and `dotfiles update` switch to shellenv automatically: they
install shellenv with mise and run `shellenv apply`. Or do it yourself: install shellenv, run
`shellenv diff` to see what changes, and `shellenv apply` to do it. `apply` takes over your
dotfiles setup:

- `profile` and `[[orgs]]` of `~/.config/dotfiles/config.toml` go to
  `~/.config/shellenv/config.toml`, if you don't have one yet.
- `name` and `personal_email` go to `~/.gitconfig`, if it has no `user.name` and `user.email`.
- `~/.bashrc` is yours again: your version from before dotfiles (or the default one), with the
  shellenv block on top. Lines installers appended stay.
- `~/.bashrc.local` and `~/.config/shell/local.sh` keep working: shellenv's bashrc loads them.
- The files dotfiles wrote are removed. Files you edited stay, and `apply` says so.
- The dotfiles program is removed, and `~/.config/dotfiles` goes to
  `~/.local/state/shellenv/backup/`.

shellenv sets up bash only. `shellenv doctor` tells you if something of dotfiles is left.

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
| [ripgrep](https://github.com/BurntSushi/ripgrep) | `rg`: search text |
| [fd](https://github.com/sharkdp/fd) | Find files |
| [prek](https://prek.j178.dev/) | Runs the git hooks of a repository |
| [betterleaks](https://github.com/betterleaks/betterleaks) | Finds secrets before you commit them |
| [gh](https://cli.github.com/) | The GitHub CLI: pull requests, CI status, see [forges](git.md#forges) |
| [tmux](additional-tools.md#tmux) | Keeps programs running after you close the terminal. Not on native Windows (Git Bash, MSYS2) |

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
`.git/hooks`.

## Source

[github.com/guettli/shellenv](https://github.com/guettli/shellenv). Issues and pull requests
are welcome.
