# Additional tools

shellenv installs these small helpers too. You don't need them to start. Try them once you
feel at home in the shell.

## zoxide: jump to directories { #zoxide }

[zoxide](https://github.com/ajeetdsouza/zoxide) remembers the directories you use. Type `z`
and a part of the name:

```bash
z infra          # jumps to ~/projects/infra, if you were there before
z pro inf        # several parts: the best match for both
zi               # pick from a list (with fzf)
```

It learns while you work with `cd`. A new directory needs one `cd` first.

See the [zoxide docs](https://github.com/ajeetdsouza/zoxide#getting-started) for more, or ask
your favorite AI tool.

## micro: a simple editor in the terminal { #micro }

[micro](https://micro-editor.github.io/) works like the editors you know: Ctrl-S saves, Ctrl-Q
quits, Ctrl-C and Ctrl-V copy and paste, and the mouse works.

```bash
micro notes.txt
```

shellenv makes micro the default editor (`$EDITOR`), so git opens it for a commit message. In the
terminal of VS Code, git opens VS Code instead. On a server without micro, use
[vim](ssh-and-vim.md#vim).

See the [micro docs](https://micro-editor.github.io/help.html) for more, or ask your favorite AI
tool.

## tealdeer: short examples { #tealdeer }

`man` pages are long. `tldr` ([tealdeer](https://github.com/tealdeer-rs/tealdeer)) shows the
five commands you most likely want:

```bash
tldr tar         # how do I pack and unpack an archive?
tldr rsync
tldr --update    # download the newest examples
```

See the [tldr pages](https://tldr.sh/) for more, or ask your favorite AI tool.
