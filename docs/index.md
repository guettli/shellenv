# shellenv

**A shell environment for Linux, macOS and Windows, for vibe-coding fun or boring automation. Tool and docs.**

*These docs are my personal opinions. Take what helps you. — Thomas, author of shellenv*

shellenv has two parts:

- **The tool** sets up a shell environment in your home directory (`$HOME`): bash, a prompt and
  pinned command line tools.
- **The docs** introduce the tools for modern, git-based automation, page by page, briefly.
  Each page links to the upstream docs for the details.

This setup helps you with:

- **[GitOps](boring-infra.md):** the desired state is in git, a
  pull request changes it, [CI](ci-cd.md#ci) checks it, and [CD](ci-cd.md#cd) rolls it out
  after the merge
- **Linux scripting:** Bash scripts in [Bash strict mode](ci-cd.md#bash-strict-mode): they stop
  at the first error
- **Software development:** [git](git.md), pinned tools with [mise](mise.md), checks on every
  commit with [prek](prek.md)
- **Vibe coding:** [AI agents](ai.md) work in the same shell, with the same tools and checks

## What you get

- **Ctrl-R** searches every command you ever typed, powered by [Atuin](atuin.md)
- **a prompt** that shows the git branch, your changes and the Kubernetes context, powered by
  [Starship](https://starship.rs/), see [The prompt](prompt.md)
- **modern tools:** `rg` and `fd` to search
- **[mise](mise.md)** installs the tools, in exactly the version a project needs
- **git, ready to use:** [prek](prek.md) hooks on every commit, and
  [betterleaks](prek.md#betterleaks) stops secrets before they reach git

!!! tip "The one rule"
    Looking at a server via ssh is OK. Changing things by hand is not.
    [Automate it](ssh.md#look-dont-touch).

shellenv changes only your user account. It needs no root and no `sudo`. `shellenv uninstall`
removes its files and restores the ones from before.

## Where to go next

Start with [VS Code](vscode.md) and [Setup](setup.md), then read the pages in order, top to
bottom. Each one is short.
