# mise

[mise](https://mise.jdx.dev/) installs tools: Python, Node.js, Terraform, kubectl, Ansible and
hundreds more. You choose the version per project. No admin rights, no `sudo`, no conflicts
between projects.

shellenv installs mise for you, and uses it to install all its own tools.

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

## Three levels

Tools live on three levels. The higher level wins, because mise puts its directories in front
of the system's in `PATH`.

| Level | Who | Install with | Where | For |
| --- | --- | --- | --- | --- |
| **Project** | the git repository | `mise use` | `mise.toml` in the repository | the exact versions this project needs. Commit it |
| **You** | your home directory | `mise use -g` | `~/.config/mise/config.toml` | tools you want everywhere |
| **System** | root, all users | `sudo apt install` | `/usr/bin` | the OS and its programs, see [OS packages](setup.md#os-packages) |

Prefer the project level. Then a colleague, CI and an AI agent all get the same versions, and
nobody has to ask "which version do you have?".

## cd switches the tools

mise watches your current directory. When you `cd` into a project, mise reads its `mise.toml`
and puts these versions in front of your `PATH`. When you leave, they are gone:

```console
$ which python3
/usr/bin/python3
$ cd ~/projects/infra        # its mise.toml says python = "3.13"
$ which python3
/home/you/.local/share/mise/installs/python/3.13.9/bin/python3
$ cd ..
$ which python3
/usr/bin/python3
```

The same happens with the [environment variables](#environment-variables-and-tasks) of the
project. You never activate anything by hand.

## Tools per project

```bash
cd ~/projects/infra
mise use python@3.13      # this project uses Python 3.13
mise use kubectl@1.34     # and this kubectl
```

This writes a `mise.toml` in the project:

```toml
[tools]
python = "3.13"
kubectl = "1.34"
```

Commit it. Everyone who clones the repository gets the same versions: they run `mise trust`
(a `mise.toml` can run commands, so mise asks first) and `mise install` once. After that,
[cd switches the tools](#cd-switches-the-tools).

`mise ls` shows what is installed and active. `mise outdated` shows what has a newer version.

## Tools for you

Tools you want everywhere, not only in one project:

```bash
mise use -g node@22
```

The `-g` writes to `~/.config/mise/config.toml`. That file is yours.

shellenv's own tools are in `~/.config/mise/conf.d/shellenv.toml`. Their versions are pinned,
and `shellenv update` brings new ones. Do not edit that file.

## Environment variables and tasks

`mise.toml` can also set environment variables and define tasks:

```toml
[env]
ANSIBLE_CONFIG = "{{config_root}}/ansible.cfg"
_.file = ".env"            # load secrets from .env, see the next page

[tasks.lint]
run = "ansible-lint"
```

`mise run lint` runs the task. Tasks are a simple way to give a project's commands a name that
everyone (and every AI tool) can find.

See the [mise docs](https://mise.jdx.dev/) for more, or ask your favorite AI tool.
