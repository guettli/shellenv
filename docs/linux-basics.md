# Linux basics

The shell is a program that runs your commands. shellenv sets up **bash**, the default shell on
most Linux systems. Type a command, press Enter, read the output.

## Moving around

```bash
pwd              # where am I?
ls               # what is here?
ll               # the same, with details and hidden files
cd projects      # go into a directory
cd ..            # one level up
cd               # back to your home directory (~)
z proj           # jump to a directory you used before, e.g. ~/projects
```

`z` learns which directories you use ([zoxide](https://github.com/ajeetdsouza/zoxide)).

Coming from Windows? Paths use `/`, not `\`. There are no drive letters: everything starts at
`/`, and your files are in your home directory `~`. Names are case-sensitive: `Notes.txt` and
`notes.txt` are two files.

**Tab** completes names. If there are several matches, each Tab shows the next one (Shift-Tab
goes back). Type `**` and press Tab to search for a file by fuzzy search
([fzf](https://github.com/junegunn/fzf)): `cat **<Tab>`.

**Ctrl-R** searches every command you ever typed ([Atuin](https://docs.atuin.sh/)). Type a few
letters, press Enter to run it, or Tab to edit it first.

!!! warning "Ctrl-C does not copy"
    In the terminal, **Ctrl-C stops the running command**. To copy and paste, use
    **Ctrl-Shift-C** and **Ctrl-Shift-V** (in Windows Terminal, Ctrl-C copies too, but only
    while text is selected).

## Files

```bash
cat notes.txt        # print a file
bat notes.txt        # the same, with colors and line numbers
less big.log         # page through a file: Space, b, /search, q to quit
micro notes.txt      # edit a file
mkdir backups        # create a directory
cp a.txt b.txt       # copy
mv a.txt old/        # move or rename
rm old/a.txt         # delete. There is no recycle bin.
```

[micro](https://micro-editor.github.io/) works like the editors you know: Ctrl-S saves, Ctrl-Q
quits, Ctrl-C and Ctrl-V copy and paste. For bigger work, use VS Code: `code .`

`toClipboard` and `fromClipboard` connect the shell with the clipboard (on WSL, the Windows
clipboard): `rg -l TODO | toClipboard`, then paste the list into a mail or chat.

## Permissions and sudo

```bash
ls -l deploy.sh      # -rw-r--r-- 1 anna anna 512 Nov 28 10:00 deploy.sh
chmod +x deploy.sh   # make it executable: -rwxr-xr-x
./deploy.sh          # run it. The ./ means "from this directory"
```

The letters show who may **r**ead, **w**rite and e**x**ecute: the owner (`anna`), the group, and
everyone else. Linux does not run a file because its name ends in `.sh`: it needs the `x`.

Your user cannot change the system. For that, put `sudo` in front. It asks for your password:
on WSL, the one you chose when Ubuntu started for the first time.

```bash
sudo apt update && sudo apt upgrade   # update all system packages (Ubuntu, Debian)
sudo apt install copyq                # install a package
```

You need `sudo` for system packages only. shellenv and the tools from [mise](mise.md) live in
your home directory and need no `sudo`.

## Search

`rg` ([ripgrep](https://github.com/BurntSushi/ripgrep)) searches text in files. `fd`
([fd](https://github.com/sharkdp/fd)) finds files by name. They replace the old `grep` and
`find`: they are faster, simpler, and they skip files that `.gitignore` lists.

On a server, `rg` and `fd` are usually not installed. There you use the old ones: `grep -r
timeout /etc` and `find /etc -name '*.conf'`.

```bash
rg timeout                 # all lines with "timeout", in all files below here
rg -i timeout              # ignore case
rg -t yaml 'port: 8080'    # only in YAML files
rg -l password             # only the file names
fd inventory               # files with "inventory" in the name
fd -e yml                  # all .yml files
fd -HI env                 # include hidden and ignored files, like .env
```

## Pipes

The `|` sends the output of one command to the next one. That is how small tools do big jobs:

```bash
ll | rg 2026                      # only the lines with "2026"
rg -l TODO | wc -l                # how many files have a TODO?
env | rg -i proxy                 # which proxy variables are set?
```

`>` writes the output to a file, `>>` appends to it: `rg error app.log > errors.txt`

## Help

```bash
tldr tar        # short examples (tealdeer)
man tar         # the full manual. q quits.
tar --help      # most commands print their options
```

## tmux

[tmux](https://github.com/tmux/tmux/wiki) keeps programs running when you close the terminal or
your SSH connection drops. `tmux` starts a session, Ctrl-B then D leaves it, `tmux attach` brings
it back. Use it for long jobs on a server, and for an
[AI agent that keeps working while you are away](ai.md#from-your-phone).

shellenv turns on the mouse in tmux: click a pane, scroll with the wheel. To select text for
copying, hold Shift while you drag.

See the linked pages for more, or ask your favorite AI tool.
