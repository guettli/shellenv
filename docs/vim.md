# vim

`vi` (or `vim`) is on almost every server. It has modes, which confuses everyone the first
time. You need only this:

| Keys | What it does |
| --- | --- |
| `vim file.conf` | Open the file. You are in *normal* mode: keys are commands, not text |
| `/word` then Enter | Search for "word". `n` jumps to the next match |
| `i` | *Insert* mode: now you type text |
| `Esc` | Back to normal mode |
| `:wq` then Enter | Save and quit |
| `:q!` then Enter | Quit without saving. Your way out when you are lost |

Remember: on a server, [look, don't touch](ssh.md#look-dont-touch). To only read a file,
`less file.conf` is simpler: `/word` searches, `q` quits.

See the [vim docs](https://www.vim.org/docs.php) (or run `vimtutor`) for more, or ask your
favorite AI tool.

