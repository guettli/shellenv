# VS Code

Use [VS Code](https://code.visualstudio.com/). It is free, it runs on Linux, macOS and Windows,
and most AI tools work in it. You edit files, run commands, and review git changes in one
window.

!!! note "Do real pros use vi?"
    Some do, and that is fine. But "pros use vi" is an outdated myth. Good engineers use the
    tool that makes them fast, and for most people that is a modern editor.

## The terminal { #terminal }

The best part is the built-in terminal (Ctrl-\` or menu **Terminal**, **New Terminal**): your
shell, right next to your files. On Windows, it is a Linux shell once VS Code is
[connected to WSL](setup.md#windows-wsl).

When a command prints a file name with a line number, Ctrl-click it (Cmd-click on macOS), and
VS Code opens the file at that line:

```text
$ rg ntp_server
roles/ntp/defaults/main.yml:3:1:ntp_server: ntp1.example.com
```

This works for error messages, ShellCheck, Ansible and test output. No copying of paths, no
searching for the line. You will love this every day.

- **Ctrl-F** searches the output of the terminal.
- **`reset; ./run-tests.sh`** clears the terminal first, so you see only the last run.
- **Ctrl-J** shows and hides the terminal. *View: Toggle Maximized Panel* makes it full size.

!!! shellenv "With shellenv"
    `rg` prints `file:line:column`, so its results are links, too. In the VS Code terminal,
    git opens VS Code for a commit message (`$EDITOR`).

## Keys worth learning { #keys }

You do not need to learn many keys. **Ctrl-Shift-P** opens the *command palette*: type a few
letters of what you want, for example "copy rel" for *Copy Relative Path of Active File*.

| Key | What it does |
| --- | --- |
| Ctrl-Shift-P | Command palette: every command, searchable |
| Ctrl-P | Open a file by typing parts of its name |
| Ctrl-Shift-F | Search in all files. Ctrl-H replaces in this file |
| Ctrl-G | Go to line |
| Ctrl-Shift-G | Source control: changed files, diffs, commit |
| Ctrl-B | Hide the side bar: full width for the file |
| Ctrl-/ | Comment or uncomment the selected lines |
| F2 | Rename a symbol everywhere |
| Ctrl-. | Quick fix for the problem under the cursor |

On macOS, use Cmd instead of Ctrl.

## Extensions { #extensions }

Good ones to start:

- [Ansible](https://marketplace.visualstudio.com/items?itemName=redhat.ansible), includes YAML
  support. For YAML files it knows the format, for example Kubernetes manifests: autocomplete
  and docs on hover.
- [ShellCheck](https://marketplace.visualstudio.com/items?itemName=timonwong.shellcheck) finds
  bugs in shell scripts while you type.
- [shell-format](https://marketplace.visualstudio.com/items?itemName=foxundermoon.shell-format)
  formats shell scripts.
- [Peacock](https://marketplace.visualstudio.com/items?itemName=johnpapa.vscode-peacock) gives
  each window its own color. Handy when you have several projects open.

On WSL, install extensions from a VS Code window that is connected to WSL, so they run in
Linux.

## Settings { #settings }

Open them with Ctrl-Shift-P, *Preferences: Open User Settings (JSON)*. Three worth adding:

```json
{
    "files.autoSave": "afterDelay",
    "terminal.integrated.scrollback": 10000,
    "editor.rulers": [100]
}
```

Auto save means no forgotten Ctrl-S before you run a command in the terminal. A bigger
scrollback keeps more output. The ruler shows where long lines start.

Settings for one project go into `.vscode/settings.json` in the repository. Commit it, so the
team shares them.

## From the shell { #code-command }

```bash
code .                  # open this directory
code notes.txt          # open a file
code -d old.yml new.yml # compare two files
code roles/ntp          # open only a subdirectory: search and replace stay inside it
```

See the [VS Code docs](https://code.visualstudio.com/docs) and Thomas's
[VS Code notes](https://github.com/guettli/golang-and-vscode) for more, or ask your favorite AI
tool.
