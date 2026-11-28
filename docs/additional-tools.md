# Additional tools

Small helpers for the shell. You don't need them to start. Try them once you feel at home in
the shell.

!!! shellenv "With shellenv"
    shellenv installs all tools on this page and sets them up.

## micro: a simple editor in the terminal { #micro }

[micro](https://micro-editor.github.io/) works like the editors you know: Ctrl-S saves, Ctrl-Q
quits, Ctrl-C and Ctrl-V copy and paste, and the mouse works.

```bash
micro notes.txt
```

Programs like git open the editor in `$EDITOR`, for example for a commit message. On a server
without micro, use `vi`.

!!! shellenv "With shellenv"
    shellenv makes micro the default editor (`$EDITOR`). In the terminal of VS Code, it is VS
    Code instead.

See the [micro docs](https://micro-editor.github.io/help.html) for more, or ask your favorite AI
tool.

## tmux: keep programs running { #tmux }

When you close the terminal or the ssh connection drops, the programs in it stop.
[tmux](https://github.com/tmux/tmux/wiki) keeps them running on the machine. Later you attach
again and see everything as you left it.

```bash
tmux new -s work       # start a session called "work"
# work as usual. Then press Ctrl-B, then d: detach, the programs keep running
tmux ls                # list the sessions
tmux attach -t work    # back in
```

Inside tmux, Ctrl-B is the prefix: press it, let go, then press the next key, in lowercase.
Ctrl-B then `c` opens a new window, Ctrl-B then `n` goes to the next one. `exit` closes a
window.

On a server without tmux: `sudo apt install tmux`.

!!! shellenv "With shellenv"
    shellenv sets `mouse on` in `~/.tmux.conf`: you can click windows and panes and scroll with
    the mouse wheel. To select text with the mouse and copy it, hold Shift (on macOS: Option).

See the [tmux wiki](https://github.com/tmux/tmux/wiki/Getting-Started) for more, or ask your
favorite AI tool.
