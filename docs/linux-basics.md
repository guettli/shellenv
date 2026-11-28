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

**Tab** completes names. Press it twice for a menu. Type `**` and press Tab to search for a file
by fuzzy search ([fzf](https://github.com/junegunn/fzf)): `cat **<Tab>`.

**Ctrl-R** searches every command you ever typed ([Atuin](https://docs.atuin.sh/)). Type a few
letters, press Enter to run it, or Tab to edit it first.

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

[eza](https://eza.rocks/) is a modern `ls`. Try `eza --tree` to see a directory as a tree.

## Search

`rg` ([ripgrep](https://github.com/BurntSushi/ripgrep)) searches text in files. `fd`
([fd](https://github.com/sharkdp/fd)) finds files by name. They replace the old `grep` and
`find`: they are faster, simpler, and they skip files that `.gitignore` lists.

```bash
rg timeout                 # all lines with "timeout", in all files below here
rg -i timeout              # ignore case
rg -t yaml 'port: 8080'    # only in YAML files
rg -l password             # only the file names
fd inventory               # files with "inventory" in the name
fd -e yml                  # all .yml files
fd -H env                  # include hidden files, like .env
```

## Pipes

The `|` sends the output of one command to the next one. That is how small tools do big jobs:

```bash
ll | rg 2026                      # only the lines with "2026"
rg -l TODO | wc -l                # how many files have a TODO?
journalctl -u ssh | less          # page through a long log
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
it back. Use it for long jobs on a server.

See the linked pages for more, or ask your favorite AI tool.
