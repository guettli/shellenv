# Setup

## VS Code first

Install [VS Code](https://code.visualstudio.com/) on the machine you work on. Why, and how to
use it: [VS Code](vscode.md).

## Your system

| You use | What to do |
| --- | --- |
| **Linux** | Go to [Linux](#linux) |
| **macOS** | Go to [macOS](#macos) |
| **Windows** | WSL (a real Linux) or native (Git Bash, MSYS2). See [WSL or native?](#windows) |

**Which Linux?** Take the latest Ubuntu LTS (long term support): on WSL, in a VM, and on a new
machine. It is what most guides and colleagues use.

## Linux

1. Install [VS Code](https://code.visualstudio.com/docs/setup/linux) the way your distribution
   recommends.
2. Install the [OS packages](#os-packages) below.
3. Open a terminal and [install shellenv](#install).

## macOS

1. Install [VS Code](https://code.visualstudio.com/docs/setup/mac).
2. Install [Homebrew](https://brew.sh/), the package manager for macOS. Its installer also
   installs Apple's Command Line Tools, which bring git.
3. Install a current bash. macOS ships bash 3.2 from 2007. Homebrew has the current one:

    ```bash
    brew install bash bash-completion@2
    ```

4. Allow it as a login shell. `chsh` accepts only shells listed in `/etc/shells`:

    ```bash
    echo "$(brew --prefix)/bin/bash" | sudo tee -a /etc/shells
    ```

5. Open a terminal and [install shellenv](#install).
6. Make bash your login shell: macOS starts zsh in a new terminal. With Homebrew's bash on an
   Apple Silicon Mac, that is `chsh -s /opt/homebrew/bin/bash` (Intel: `/usr/local/bin/bash`).
   Then open a new terminal.

The macOS Terminal starts bash as a *login shell*. A login shell reads `~/.bash_profile`, not
`~/.bashrc`. So `~/.bash_profile` should load `~/.bashrc`:

```bash
[ -f ~/.bashrc ] && . ~/.bashrc
```

Prefer to stay with bash 3.2? Then install `bash-completion` instead of `bash-completion@2`:
version 2 needs bash 4.2 or newer.

!!! shellenv "With shellenv"
    - shellenv works with bash 3.2, too.
    - At the end, the installer tells you the `chsh` command, with a bash listed in
      `/etc/shells`: Homebrew's, if you did step 4, else `/bin/bash`.
    - If you have none of `~/.bash_profile`, `~/.bash_login` and `~/.profile`, shellenv creates
      `~/.bash_profile`. It loads Homebrew (on Apple Silicon, Homebrew adds itself only to
      zsh's `~/.zprofile`), silences the "default shell is now zsh" message, and loads
      `~/.bashrc`. If your own `~/.bash_profile` does not load `~/.bashrc`, `shellenv apply`
      and `shellenv doctor` print the line to add.
    - shellenv's bashrc loads Homebrew's bash-completion, the version that fits your bash.
      `shellenv doctor` tells you if it is missing or the wrong one.

See [Homebrew's docs](https://docs.brew.sh/) for more, or ask your favorite AI tool.

## Windows: WSL or native? { #windows }

You have two ways to get bash on Windows:

- **WSL** (Windows Subsystem for Linux) runs a real Linux next to Windows. Everything in these
  docs works there as written, and it is the same Linux as on your servers and in containers.
  It needs admin rights and virtualization in the BIOS.
- **Native:** [Git Bash](https://gitforwindows.org/) (comes with Git for Windows) or
  [MSYS2](https://www.msys2.org/). bash and the usual commands run directly on Windows, on your
  Windows files. No virtual machine.

Both work. Take WSL when you work on Linux servers, with containers, or with tools that exist
only for Linux (tmux, for example). Take native when WSL is not allowed or not possible on your
laptop, or when you mostly work with Windows files and Windows programs.

## Windows: WSL { #windows-wsl }

WSL runs a real Linux next to Windows. You need nothing else: no virtual machine to manage, no
dual boot.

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

## Windows: Git Bash or MSYS2 { #windows-native }

[Git Bash](https://gitforwindows.org/) comes with Git for Windows. It is the easy start.
[MSYS2](https://www.msys2.org/) is bigger: it has a package manager (`pacman`) with many more
Unix tools. Both run bash, not PowerShell or cmd.

1. Install VS Code, Git for Windows and [mise](https://mise.jdx.dev/installing-mise.html) in
   PowerShell:

    ```powershell
    winget install Microsoft.VisualStudioCode
    winget install Git.Git
    winget install jdx.mise
    ```

2. Make Git Bash the terminal of VS Code: Ctrl-Shift-P, *Terminal: Select Default Profile*,
   *Git Bash*.
3. MSYS2 only: install it with `winget install MSYS2.MSYS2`, open the *MSYS2 UCRT64* terminal,
   and run the two commands [below](#msys2).
4. Open a new Git Bash (or MSYS2 UCRT64) terminal from the Start menu, so it sees the new
   programs. Then [install shellenv](#install-windows).

Git Bash and MSYS2 terminals start bash as a *login shell*. It reads `~/.bash_profile`, not
`~/.bashrc`. So `~/.bash_profile` should load `~/.bashrc`:

```bash
[ -f ~/.bashrc ] && . ~/.bashrc
```

Your home directory (`~`, `$HOME`) is your Windows home: `C:\Users\<you>`, in bash
`/c/Users/<you>`. Drive `C:` is `/c/`. tmux does not run on native Windows.

!!! warning "Line endings"
    Git for Windows converts line endings to Windows style (`\r\n`) on checkout, by default.
    bash fails on such scripts with `$'\r': command not found`. To keep the files as they are
    in the repository, run this before you clone:

    ```bash
    git config --global core.autocrlf false
    ```

### MSYS2: PATH and HOME { #msys2 }

MSYS2 ignores the Windows `PATH` by default, so it does not find the programs winget
installed. And its HOME is `/home/<you>` (`C:\msys64\home\<you>`), but Windows programs like
mise and VS Code use `C:\Users\<you>`. Run this in an MSYS2 terminal to fix both:

```bash
setx MSYS2_PATH_TYPE inherit
sed -i 's/^db_home:.*/db_home: windows/' /etc/nsswitch.conf
```

Then open a new MSYS2 terminal. Copy what you need from the old HOME (`.ssh`, `.bash_history`,
...) to `C:\Users\<you>`.

!!! shellenv "With shellenv"
    - If you have none of `~/.bash_profile`, `~/.bash_login` and `~/.profile`, shellenv creates
      `~/.bash_profile` that loads `~/.bashrc`.
    - `shellenv doctor` checks that HOME is your Windows home and prints the fix if not. In
      MSYS2, it tells you to install `bash-completion` with `pacman`. Git Bash needs nothing.
    - shellenv does not install tmux on Windows: it has no Windows build.

See the [Git for Windows FAQ](https://gitforwindows.org/faq.html) and the
[MSYS2 docs](https://www.msys2.org/docs/what-is-msys2/) for more, or ask your favorite AI tool.

## Install shellenv { #install }

In your Linux or macOS terminal (on WSL: the Ubuntu tab):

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

### Git Bash and MSYS2 { #install-windows }

The script above does not run on native Windows: it prints these steps instead. mise installs
shellenv. In Git Bash or MSYS2:

```bash
mise use -g github:guettli/shellenv
mise exec -- shellenv apply
```

Then open a new terminal and run `shellenv tips` and `shellenv doctor`, as above. shellenv sets
up bash: in PowerShell or cmd, you see none of it.

## Installed by the OS, not by mise { #os-packages }

mise installs command line tools in your home directory. Some programs belong to the operating
system instead: install them with `apt` (Linux, as
[root via sudo](linux-basics.md#permissions-and-sudo)), `brew` (macOS), `winget` (Windows) or
`pacman` (MSYS2).

| Program | What for | Install |
| --- | --- | --- |
| [CopyQ](https://hluk.github.io/CopyQ/) | Clipboard history: everything you copied, searchable. On WSL, install it on Windows: it sees the clipboard shared with Linux | `sudo apt install copyq`, macOS: `brew install --cask copyq`, Windows: `winget install hluk.CopyQ` |
| git, curl | The installer needs them. Often already there | `sudo apt install git curl`, macOS: with Homebrew, Windows: `winget install Git.Git` |
| bash-completion | Tab completion for more commands | `sudo apt install bash-completion`, macOS: see [above](#macos), MSYS2: `pacman -S bash-completion`, Git Bash: completes git commands out of the box |
| [Meld](https://meldmerge.org/) | Compare files and directories, `git difftool`, see [Git](git.md#meld) | `sudo apt install meld`, Windows: `winget install Meld.Meld`, macOS: see [meldmerge.org](https://meldmerge.org/) |

See the linked guides for more, or ask your favorite AI tool.
