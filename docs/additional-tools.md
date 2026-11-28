# Additional tools

Small helpers for the shell. You don't need them to start. Try them once you feel at home in
the shell.

!!! shellenv "With shellenv"
    shellenv installs all tools on this page and sets them up in `~/.bashrc`.

## micro: a simple editor in the terminal { #micro }

[micro](https://micro-editor.github.io/) works like the editors you know: Ctrl-S saves, Ctrl-Q
quits, Ctrl-C and Ctrl-V copy and paste, and the mouse works.

```bash
micro notes.txt
```

Programs like git open the editor in `$EDITOR`, for example for a commit message. On a server
without micro, use [vim](vim.md).

!!! shellenv "With shellenv"
    shellenv makes micro the default editor (`$EDITOR`). In the terminal of VS Code, it is VS
    Code instead.

See the [micro docs](https://micro-editor.github.io/help.html) for more, or ask your favorite AI
tool.
