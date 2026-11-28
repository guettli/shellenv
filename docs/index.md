# shellenv

**A shell environment for Linux and WSL, for vibe-coding fun or boring automation. Tool and docs.**

You know Windows. You want to automate your infrastructure work: with scripts, with Ansible, with
git and CI, maybe with an AI assistant at your side. For all of that, you need a good Linux
command line.

shellenv gives you that command line with one command. These docs explain the basics, page by
page, briefly. Each page links to the upstream docs for the details.

## What you get

- **Ctrl-R** searches every command you ever typed
- **a prompt** that shows the git branch, your changes and the Kubernetes context
- **modern tools:** `rg` and `fd` to search, `bat` to show files, `micro` as a simple editor
- **[mise](mise.md)** installs the tools, in exactly the version a project needs
- **git, ready to use:** [prek](checks.md) hooks on every commit, and
  [betterleaks](checks.md#betterleaks) stops secrets before they reach git

!!! tip "The one rule"
    Looking at a server via ssh is OK. Changing things by hand is not.
    [Automate it](ssh-and-vim.md#look-dont-touch).

shellenv changes only your user account. It needs no root and no `sudo`. You can undo it with
`shellenv uninstall`.

## Install

On Windows, set up [WSL](setup.md) first. Then, in your Linux terminal:

```bash
curl -fsSL https://raw.githubusercontent.com/guettli/shellenv/main/install.sh | sh
```

Open a new terminal, then run:

```bash
shellenv tips     # what your new shell can do
shellenv doctor   # check the setup; it prints a fix for each problem
```

## Where to go next

| Page | What you learn |
| --- | --- |
| [Setup](setup.md) | WSL, terminal and VS Code |
| [Linux basics](linux-basics.md) | Moving around, files, searching, the editor |
| [ssh and vim](ssh-and-vim.md) | Reach a server, read a file there, and [why you should not change things by hand](ssh-and-vim.md#look-dont-touch) |
| [Git and the prompt](git.md) | Version control in five minutes, and what your prompt tells you |
| [mise](mise.md) | Tools and versions per project |
| [Secrets in .env](secrets.md) | Where passwords and tokens belong |
| [Checks and CI](checks.md) | prek, betterleaks and GitHub Actions |
| [Bash or Ansible?](bash-vs-ansible.md) | Which one for which job |
| [Working with AI](ai.md) | Vibe coding, safely |
| [shellenv reference](reference.md) | Commands, files, tools |
