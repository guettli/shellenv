# Linux basics

The shell is a program that runs your commands. On most Linux systems, it is **bash**. Type a
command, press Enter, read the output.

New to the command line? Work through Ubuntu's tutorial
[The Linux command line for beginners](https://documentation.ubuntu.com/desktop/en/latest/tutorial/the-linux-command-line-for-beginners/).
This page is the short version.

!!! shellenv "With shellenv"
    Plain text on these pages is true without shellenv. Boxes like this one show what shellenv
    sets up for you.

## Moving around

```bash
pwd              # where am I?
ls               # what is here?
ls -la           # the same, with details and hidden files
cd projects      # go into a directory
cd ..            # one level up
cd               # back to your home directory (~)
```

Coming from Windows? Paths use `/`, not `\`. There are no drive letters: everything starts at
`/`, and your files are in your home directory `~`. Names are case-sensitive: `Notes.txt` and
`notes.txt` are two files. In Git Bash and MSYS2, drive `C:` is `/c/`, and names are not
case-sensitive: these use the Windows file system.

**Tab** completes names. **Ctrl-R** searches the commands you typed before.

!!! shellenv "With shellenv"
    - `ll` is short for `ls -alF`.
    - If there are several matches, each Tab shows the next one (Shift-Tab goes back).
    - Type `**` and press Tab to search for a file by fuzzy search
      ([fzf](https://github.com/junegunn/fzf)): `cat **<Tab>`.
    - Ctrl-R searches every command you ever typed, in all terminals, with
      [Atuin](atuin.md). Type a few letters, press Enter to run it, or Tab to edit it first.

!!! warning "Ctrl-C does not copy"
    In the terminal, **Ctrl-C stops the running command**. To copy and paste, use
    **Ctrl-Shift-C** and **Ctrl-Shift-V** (in Windows Terminal, Ctrl-C copies too, but only
    while text is selected). On macOS, Cmd-C and Cmd-V copy and paste.

## Files

```bash
cat notes.txt        # print a file
less big.log         # page through a file: Space, b, /search, q to quit
code notes.txt       # edit a file in VS Code
mkdir backups        # create a directory
cp a.txt b.txt       # copy
mv a.txt old/        # move or rename
rm old/a.txt         # delete. There is no recycle bin.
```

`code notes.txt` shows a file in VS Code, `code .` opens the whole directory. For a quick edit
inside the terminal, see [micro](additional-tools.md#micro).

!!! shellenv "With shellenv"
    - `toClipboard` and `fromClipboard` connect the shell with the clipboard (on WSL, Git Bash
      and MSYS2, the Windows clipboard): `rg -l TODO | toClipboard`, then paste the list into a
      mail or chat.
      On a Linux desktop they need `wl-clipboard` or `xclip`; `shellenv doctor` tells you.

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

You need `sudo` for system packages only. Tools in your home directory, like shellenv and the
tools from [mise](mise.md), need no `sudo`.

## PATH: where the shell finds commands

When you type `kubectl`, bash looks for a file named `kubectl` in the directories listed in the
variable `PATH`, from left to right. The first one wins.

```bash
echo "$PATH" | tr ':' '\n'   # one directory per line
which kubectl                 # which kubectl runs?
type -a python3               # all of them, first one wins
```

"Command not found" means: no directory in `PATH` has it. Installing a tool means: put it in a
directory that is on `PATH`, or add its directory to `PATH`.

!!! shellenv "With shellenv"
    shellenv's bashrc (`~/.config/shellenv/bashrc`, loaded at the top of `~/.bashrc`) puts
    `~/.local/bin`, mise's shims and `~/bin` in front of `PATH`, in this order.
    [mise](mise.md) then puts your own tools, and the tools of the project you are in, in
    front of all of them.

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

!!! shellenv "With shellenv"
    `rg` and `fd` come with shellenv. `rg` also searches hidden files (but not `.git`), and
    prints `file:line:column`, so you can [Ctrl-click](vscode.md#terminal) the result in
    VS Code.

## Pipes

The `|` sends the output of one command to the next one. That is how small tools do big jobs:

```bash
ls -l | grep 2026                 # only the lines with "2026"
grep -rl TODO . | wc -l           # how many files have a TODO?
env | grep -i proxy               # which proxy variables are set?
journalctl -u nginx | grep -P 'error|timeout'   # lines with "error" or "timeout"
```

`grep -P` uses Perl regular expressions: `|` means "or", `\d+` a number. Without `-P`, grep
treats `|` as a normal character.

`>` writes the output to a file, `>>` appends to it: `grep error app.log > errors.txt`

## Help

```bash
man tar         # the full manual. q quits.
tar --help      # most commands print their options
```

To understand a long command, paste it into [explainshell.com](https://explainshell.com/).

!!! tip "Ask AI"
    AI tools know the Linux basics very well. Ask them: "What does `tar -xzf` do?", "Why does
    this command fail?", "Write a script that finds all log files older than 30 days." Read the
    answer before you run it.

    *I have used Linux since 1996, and I still ask AI almost every day to help me build custom
    scripts. — Thomas, author of shellenv*

More small helpers: [Additional tools](additional-tools.md).

See the free book [The Linux Command Line](https://linuxcommand.org/tlcl.php) and MIT's
[The Missing Semester of Your CS Education](https://missing.csail.mit.edu/) (for developers) for
more, or ask your favorite AI tool.
