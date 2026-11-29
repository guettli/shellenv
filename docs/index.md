# shellenv

**A shell environment for Linux and WSL, for vibe-coding fun or boring automation. Tool and docs.**

shellenv has two parts:

- **The tool** sets up a shell environment in your home directory (`$HOME`): bash, a prompt and
  pinned command line tools. One command, no root.
- **The docs** introduce the tools for modern, git-based automation, page by page, briefly.
  Each page links to the upstream docs for the details.

This setup helps you with:

- **DevOps:** automate servers and clusters from the command line, instead of clicking
- **[GitOps](gitops.md#gitops):** the desired state is in git, a pull
  request changes it, [CI](gitops.md#ci) checks it
- **Linux scripting:** [Bash scripts](bash-vs-ansible.md) that stop at the first error, and
  Ansible for many servers
- **Software development:** [git](git.md), [pinned tools](mise.md), [checks](prek.md) on
  every commit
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
