# OS packages: installed by the OS, not by mise

[mise](mise.md) installs command line tools in your home directory. Some programs belong to the operating
system instead: install them with `apt` (Linux, as
[root via sudo](linux-basics.md#permissions-and-sudo)), `brew` (macOS), `winget` (Windows) or
`pacman` (MSYS2).

| Program | What for | Install |
| --- | --- | --- |
| [CopyQ](https://hluk.github.io/CopyQ/) | Clipboard history: everything you copied, searchable. On WSL, install it on Windows: it sees the clipboard shared with Linux | `sudo apt install copyq`, macOS: see [CopyQ](https://hluk.github.io/CopyQ/), Windows: `winget install hluk.CopyQ` |
| git, curl | shellenv's installer needs them. Often already there | `sudo apt install git curl`, macOS: with Homebrew, Windows: `winget install Git.Git` |
| bash-completion | Tab completion for more commands | `sudo apt install bash-completion`, macOS: see [Setup](setup.md#macos), MSYS2: `pacman -S bash-completion`, Git Bash: completes git commands out of the box |
| [Meld](https://meldmerge.org/) | Compare files and directories, `git difftool`, see [Git](git.md#meld) | `sudo apt install meld`, Windows: `winget install Meld.Meld`, macOS: `brew install --cask meld` |

See the linked guides for more, or ask your favorite AI tool.
