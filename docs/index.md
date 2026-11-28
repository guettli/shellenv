# shellenv

**A shell environment for Linux and WSL, for vibe-coding fun or boring automation. Tool and docs.**

This setup helps you with:

- **DevOps:** automate servers and clusters from the command line, instead of clicking
- **[GitOps](checks.md#gitops-git-decides-what-runs):** the desired state is in git, a pull
  request changes it, [CI](checks.md#ci) checks it
- **Linux scripting:** [Bash](bash-vs-ansible.md) scripts that fail loudly, and
  [Ansible](bash-vs-ansible.md) for many servers
- **Software development:** [git](git.md), [pinned tools](mise.md), [checks](checks.md) on
  every commit
- **Vibe coding:** [AI agents](ai.md) work in the same shell, with the same tools and checks

You know Windows. You want to automate your infrastructure work: with scripts, with Ansible, with
git and CI, maybe with an AI assistant at your side. For all of that, you need a good Linux
command line.

shellenv gives you that command line with one command. These docs explain the basics, page by
page, briefly. Each page links to the upstream docs for the details.

## What you get

- **Ctrl-R** searches every command you ever typed
- **a prompt** that shows the git branch, your changes and the Kubernetes context
- **modern tools:** `rg` and `fd` to search, `bat` to show files
- **[mise](mise.md)** installs the tools, in exactly the version a project needs
- **git, ready to use:** [prek](checks.md) hooks on every commit, and
  [betterleaks](checks.md#betterleaks) stops secrets before they reach git

!!! tip "The one rule"
    Looking at a server via ssh is OK. Changing things by hand is not.
    [Automate it](ssh-and-vim.md#look-dont-touch).

shellenv changes only your user account. It needs no root and no `sudo`. You can undo it with
`shellenv uninstall`.

## Install

First read [Setup](setup.md): install VS Code, and on Windows also WSL. Then, in your Linux or
macOS terminal (on Windows: the Ubuntu tab):

```bash
curl -fsSL https://raw.githubusercontent.com/guettli/shellenv/main/install.sh | sh
```

Open a new terminal (the old one does not know the new commands yet), then run:

```bash
shellenv tips     # what your new shell can do
shellenv doctor   # check the setup; it prints a fix for each problem
```

## Where to go next

Start with [Setup](setup.md), then read the pages in order, top to bottom. Each one is short.
