# Setup

## VS Code first

Install [VS Code](https://code.visualstudio.com/) on the machine you work on. Why, and how to
use it: [VS Code](vscode.md).

## Your system

| You use | What to do |
| --- | --- |
| **Linux** | Fine. Go to [Linux](#linux) |
| **macOS** | Fine, but less tested. Go to [macOS](#macos) |
| **Windows** | Use WSL, it gives you a real Linux. Go to [Windows: WSL](#windows-wsl) |

**Which Linux?** Take the latest Ubuntu LTS (long term support): on WSL, in a VM, and on a new
machine. It is what most guides and colleagues use.

## Linux

1. Install [VS Code](https://code.visualstudio.com/docs/setup/linux) the way your distribution
   recommends.
2. Install the [OS packages](#os-packages) below.
3. Open a terminal and [install shellenv](#install).

## macOS

1. Install [VS Code](https://code.visualstudio.com/docs/setup/mac).
2. Open a terminal and [install shellenv](#install).

!!! shellenv "With shellenv"
    macOS starts zsh in a new terminal, but shellenv sets up bash. The installer tells you the
    command to switch, for example `chsh -s /bin/bash`. shellenv also creates `~/.bash_profile` (if you
    have none), because the macOS Terminal starts bash as a login shell, which skips
    `~/.bashrc`.

shellenv should work on macOS, too, but it is less tested there. Run `shellenv doctor`: it tells
you what to change.

## Windows: WSL

WSL (Windows Subsystem for Linux) runs a real Linux next to Windows. You need nothing else: no
virtual machine to manage, no dual boot.

1. Install WSL with Ubuntu: [Microsoft's guide](https://learn.microsoft.com/windows/wsl/install).
   It is one command in an admin terminal: `wsl --install`. It installs the current Ubuntu
   LTS. It needs admin rights and virtualization in the BIOS. On a company laptop, you may
   need a ticket to IT.
2. Use [Windows Terminal](https://learn.microsoft.com/windows/terminal/). It has a tab for
   Ubuntu.
3. Install [VS Code](https://code.visualstudio.com/) on Windows, with the
   [WSL extension](https://code.visualstudio.com/docs/remote/wsl). Install the other extensions
   (see [VS Code](vscode.md#extensions)) from a VS Code window that is connected to WSL, so
   they run in Linux.
4. Open the Ubuntu tab and install the [OS packages](#os-packages) below.
5. [Install shellenv](#install).

!!! warning "Work in the Linux file system"
    Keep your projects in your Linux home directory (`~/projects`), not below `/mnt/c/`.
    `/mnt/c` is your Windows drive. It works, but git and every tool are much slower there,
    and file permissions get lost.

    Clone with git in WSL, not with Git for Windows. Otherwise the files get Windows line
    endings, and scripts fail with `/usr/bin/env: 'bash\r': No such file or directory`.

Open a project in VS Code from the Linux shell:

```bash
cd ~/projects/my-repo
code .
```

VS Code runs on Windows, but its terminal, git and extensions run inside Linux. This is what you
want.

Your Windows files are at `/mnt/c/Users/<you>/`. From Windows, you see your Linux files in
Explorer under `\\wsl$\Ubuntu\home\<you>`, or with `explorer.exe .` in the shell.

!!! tip "VPN and DNS"
    Corporate VPN clients often break name resolution in WSL. On Windows 11, mirrored networking
    usually helps: put `networkingMode=mirrored` below `[wsl2]` in `%UserProfile%\.wslconfig`,
    then run `wsl --shutdown`. See
    [WSL networking](https://learn.microsoft.com/windows/wsl/networking#mirrored-mode-networking).

## Install shellenv { #install }

In your Linux or macOS terminal (on Windows: the Ubuntu tab):

```bash
curl -fsSL https://raw.githubusercontent.com/guettli/shellenv/main/install.sh | sh
```

Open a new terminal (the old one does not know the new commands yet), then run:

```bash
shellenv tips     # what your new shell can do
shellenv doctor   # check the setup; it prints a fix for each problem
```

Do you use [mise](https://mise.jdx.dev/) already? Then you can install shellenv with it instead
of the script above:

```bash
mise use -g github:guettli/shellenv
mise exec -- shellenv apply
```

Later, `shellenv update` updates shellenv. It uses mise if mise installed it.

## Installed by the OS, not by mise { #os-packages }

mise installs command line tools in your home directory. Some programs belong to the operating
system instead: install them with `apt` (Linux, as [root via sudo](linux-basics.md#permissions-and-sudo))
or `winget` (Windows).

| Program | What for | Install |
| --- | --- | --- |
| [CopyQ](https://hluk.github.io/CopyQ/) | Clipboard history: everything you copied, searchable. On WSL, install it on Windows: it sees the clipboard shared with Linux | `sudo apt install copyq`, Windows: `winget install hluk.CopyQ` |
| git, curl | The installer needs them. Often already there | `sudo apt install git curl` |
| bash-completion | Tab completion for more commands | `sudo apt install bash-completion` |
| [Meld](https://meldmerge.org/) | Compare files and directories, `git difftool`, see [Git](git.md#meld) | `sudo apt install meld` |

See the linked guides for more, or ask your favorite AI tool.
