# shellenv

A shell environment for Linux, macOS and Windows, for vibe-coding fun or boring automation. Tool and docs.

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

## macOS

The command above works on macOS. macOS starts zsh and ships bash 3.2: shellenv sets up bash and
tells you how to switch (`chsh`). A current bash and bash-completion come from Homebrew, see
[Setup](https://guettli.github.io/shellenv/setup/#macos).

## Windows

On Windows, use WSL and the command above, or native Windows: Git Bash or
[MSYS2](https://www.msys2.org/). shellenv sets up bash there, not PowerShell or cmd.
`install.sh` does not run on native Windows. Install Git for Windows (it brings Git Bash) and
mise in PowerShell:

```powershell
winget install Git.Git
winget install jdx.mise
```

**MSYS2 only:** run these in an MSYS2 terminal. The first lets MSYS2 find the programs winget
installed. The second makes your Windows home (`C:\Users\<you>`) your HOME, where shellenv
writes. Copy what you need from the old HOME (`/home/<you>`: `.ssh`, `.bash_history`, ...) to
it.

```bash
setx MSYS2_PATH_TYPE inherit
sed -i 's/^db_home:.*/db_home: windows/' /etc/nsswitch.conf
```

Then open a new Git Bash or MSYS2 terminal from the Start menu and run:

```bash
mise use -g github:guettli/shellenv
mise exec -- shellenv apply
```

Git Bash and MSYS2 terminals start login shells, so `apply` also creates a `~/.bash_profile`
that loads `~/.bashrc` (if you have none). tmux is not installed on Windows: it has no Windows
build. WSL or native? See [Setup](https://guettli.github.io/shellenv/setup/#windows).

You get [Starship](https://starship.rs/) (prompt), [Atuin](https://atuin.sh/) (Ctrl-R),
[fzf](https://github.com/junegunn/fzf), [ripgrep](https://github.com/BurntSushi/ripgrep),
[fd](https://github.com/sharkdp/fd), [gh](https://cli.github.com/),
[micro](https://micro-editor.github.io/),
[tmux](https://github.com/tmux/tmux) (not on Windows), [prek](https://prek.j178.dev) and
[betterleaks](https://github.com/betterleaks/betterleaks), all installed and pinned with
[mise](https://mise.jdx.dev/). Every commit is checked for secrets.

It changes only your user account. It needs no root, and `shellenv uninstall` undoes it.

## Configuration

You don't need any. Your git name and email are in `~/.gitconfig`; `shellenv apply` asks for
them if git does not know them yet.

A work email for the repositories of your company's organization? Write
`~/.config/shellenv/config.toml`, then run `shellenv apply`:

```toml
[[orgs]]
url   = "github.com/your-company"
email = "you@your-company.com"
```

The file holds only `[[orgs]]` (one table per organization) and `profile` (personal settings
from [`templates/profiles`](templates/profiles)). See the
[reference](https://guettli.github.io/shellenv/reference/#config-file).

## Coming from dotfiles?

shellenv is the successor of [guettli/dotfiles](https://github.com/guettli/dotfiles).
Since dotfiles v0.1.33, `dotfiles apply` and `dotfiles update` switch to shellenv automatically.
`shellenv apply` takes over a dotfiles setup: your config, your `~/.bashrc` and your local
files. It removes dotfiles itself. See the
[reference](https://guettli.github.io/shellenv/reference/#coming-from-dotfiles).

## Docs

The guide is at **<https://guettli.github.io/shellenv/>**. Start with
[VS Code](https://guettli.github.io/shellenv/vscode/), then read the pages in order. Each one is
short.

## Contributing

Want to improve shellenv itself? See [DEVELOPING.md](DEVELOPING.md). You don't need it to use
shellenv.
