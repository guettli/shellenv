# Atuin: your shell history

Plain bash keeps your history too: Ctrl-R searches it backwards, one match at a time.
[Atuin](https://atuin.sh/) replaces that with a full search: every command you ever typed, in
all terminals, with the matches shown as you type.

!!! shellenv "With shellenv"
    shellenv installs Atuin and binds it to Ctrl-R, but not to the Up arrow (in shellenv's bashrc).
    The keys and settings on this page are shellenv's configuration, in
    `~/.config/atuin/config.toml`.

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
  if you run `atuin register` (first machine) or `atuin login`.

!!! shellenv "With shellenv"
    shellenv installs Atuin, but does not run `atuin login` for you. Sync stays off until you
    do.

See the [Atuin docs](https://docs.atuin.sh/) for more, or ask your favorite AI tool.
