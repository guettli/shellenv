# Setup

## Use VS Code

Use [VS Code](https://code.visualstudio.com/). It is free, it runs on Linux, macOS and Windows,
and most AI tools work in it. Good extensions to start:
[Ansible](https://marketplace.visualstudio.com/items?itemName=redhat.ansible) (includes YAML),
[ShellCheck](https://marketplace.visualstudio.com/items?itemName=timonwong.shellcheck) and
[GitHub Pull Requests](https://marketplace.visualstudio.com/items?itemName=GitHub.vscode-pull-request-github).

The best part is the built-in terminal (menu **Terminal**, **New Terminal**): your shell, right
next to your files. On Windows, it is a Linux shell once VS Code is
[connected to WSL](#windows-wsl). When a command prints a file name with a line number,
Ctrl-click it (Cmd-click on macOS),
and VS Code opens the file at that line:

```text
$ rg ntp_server        # output as configured by shellenv
roles/ntp/defaults/main.yml:3:1:ntp_server: ntp1.example.com
```

This works for `rg`, error messages, ShellCheck, Ansible and test output. No copying of paths,
no searching for the line. You will use this every day.

!!! note "Do real pros use vi?"
    Some do, and that is fine. But "pros use vi" is an outdated myth. Good engineers use the
    tool that makes them fast, and for most people that is a modern editor. You only need a
    few [vim keys](ssh-and-vim.md#vim) for the rare edit on a server.

## Your system

| You use | What to do |
| --- | --- |
| **Linux** | Fine. Go to [Linux](#linux) |
| **macOS** | Fine, but less tested. Go to [macOS](#macos) |
| **Windows** | Use WSL, it gives you a real Linux. Go to [Windows: WSL](#windows-wsl) |

## Linux

1. Install [VS Code](https://code.visualstudio.com/docs/setup/linux) the way your distribution
   recommends.
2. Install the [OS packages](#os-packages) below.
3. Open a terminal and [install shellenv](index.md#install).

## macOS

1. Install [VS Code](https://code.visualstudio.com/docs/setup/mac).
2. Open a terminal and [install shellenv](index.md#install).

shellenv should work on macOS, too, but it is less tested there. Run `shellenv doctor`: it tells
you what to change.

## Windows: WSL

WSL (Windows Subsystem for Linux) runs a real Linux next to Windows. You need nothing else: no
virtual machine to manage, no dual boot.

1. Install WSL with Ubuntu: [Microsoft's guide](https://learn.microsoft.com/windows/wsl/install).
   It is one command in an admin terminal: `wsl --install`. It needs admin rights and
   virtualization in the BIOS. On a company laptop, you may need a ticket to IT.
2. Use [Windows Terminal](https://learn.microsoft.com/windows/terminal/). It has a tab for
   Ubuntu.
3. Install [VS Code](https://code.visualstudio.com/) on Windows, with the
   [WSL extension](https://code.visualstudio.com/docs/remote/wsl). Install the other extensions
   (the ones [above](#use-vs-code)) from a VS Code window that is connected to WSL, so they run
   in Linux.
4. Open the Ubuntu tab and [install shellenv](index.md#install).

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

## Behind a corporate proxy { #proxy }

If `curl`, `git` or the shellenv install fail with a timeout or a certificate error, your
company probably uses a proxy, and maybe a firewall that inspects TLS. Ask IT for the proxy
address and the company's root certificate. Then:

```bash
# in ~/.bashrc.local
export HTTPS_PROXY=http://proxy.example.com:8080
export HTTP_PROXY=$HTTPS_PROXY
export NO_PROXY=localhost,127.0.0.1,.example.com
# some tools read only the lowercase names
export https_proxy=$HTTPS_PROXY http_proxy=$HTTP_PROXY no_proxy=$NO_PROXY
```

Before shellenv is installed, nothing reads `~/.bashrc.local`: run the `export` lines in the
terminal too, then install.

`sudo` does not pass these variables on, so `sudo apt` needs its own setting:

```bash
printf 'Acquire::http::Proxy "%s";\nAcquire::https::Proxy "%s";\n' "$HTTPS_PROXY" "$HTTPS_PROXY" |
    sudo tee /etc/apt/apt.conf.d/95proxy
```

```bash
# trust the company's root certificate (Ubuntu, Debian)
sudo cp company-root-ca.crt /usr/local/share/ca-certificates/
sudo update-ca-certificates
```

Many people behind one company IP address share GitHub's limit for anonymous downloads, and mise
downloads its tools from GitHub. If `mise install` fails with "rate limit", log in with
`gh auth login` (see [Git](git.md#github-login)): mise uses gh's login by itself. If gh is not
installed yet, create a token on GitHub (Settings, Developer settings, fine-grained token, no
permissions needed) and put `export MISE_GITHUB_TOKEN=...` into `~/.bashrc.local`.

## Installed by the OS, not by mise { #os-packages }

mise installs command line tools in your home directory. Some programs belong to the operating
system instead: install them with `apt` (Linux, as [root via sudo](linux-basics.md#permissions-and-sudo))
or `winget` (Windows).

| Program | What for | Install |
| --- | --- | --- |
| [CopyQ](https://hluk.github.io/CopyQ/) | Clipboard history: everything you copied, searchable. On WSL, install it on Windows: it sees the clipboard shared with Linux | `sudo apt install copyq`, Windows: `winget install hluk.CopyQ` |
| bash-completion | Tab completion for more commands | `sudo apt install bash-completion` |
| ca-certificates | Trusted certificates, see [proxy](#proxy) | Usually there already |

See the linked guides for more, or ask your favorite AI tool.
