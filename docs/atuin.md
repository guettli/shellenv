# Atuin: your shell history

Press **Ctrl-R** and type a few letters. [Atuin](https://atuin.sh/) searches every command you
ever typed, in all terminals, and shows the matches as you type.

| Key | What it does |
| --- | --- |
| Ctrl-R | Open the search |
| type | Filter the list. Words can be in any order |
| Up, Down | Choose a command |
| Enter | Run it now |
| Tab | Put it on the command line, so you can change it first |
| Ctrl-R again | Switch between *this directory* and *everywhere* |
| Esc | Back, without running anything |

The search starts with the commands you ran **in this directory**. In a project, that is
usually what you want: the commands you used here last time. Press Ctrl-R again to search
everywhere.

The Up arrow stays as you know it from bash: the commands of this terminal, and of terminals you
closed before.

## Good to know

- Atuin remembers more than the command: the directory, the exit code, how long it ran.
- `atuin stats` shows the commands you use most. Good candidates for an alias or a script.
- A few well-known token formats (GitHub, AWS, Slack, Stripe) are not saved. Other passwords
  are. Keep secrets out of commands: use [`.env`](secrets.md).
- The history stays on your machine. Atuin can sync it between machines, encrypted, but only
  if you run `atuin login`. shellenv does not do that.

The config is in `~/.config/atuin/config.toml`, which shellenv manages.

See the [Atuin docs](https://docs.atuin.sh/) for more, or ask your favorite AI tool.
