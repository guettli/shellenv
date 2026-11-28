# mise

[mise](https://mise.jdx.dev/) installs tools: Python, Node.js, Terraform, kubectl, Ansible and
hundreds more. You choose the version per project. No admin rights, no `sudo`, no conflicts
between projects.

It changes your [`PATH`](linux-basics.md#path-where-the-shell-finds-commands): the list of
directories where the shell looks for commands.

!!! shellenv "With shellenv"
    shellenv installs mise, activates it in `~/.bashrc`, and uses it to install all its own
    tools.

## Three levels

Tools live on three levels:

| Level | Install with | For |
| --- | --- | --- |
| **System** (root, all users) | `sudo apt install`, on macOS `brew` | the OS and its programs, see [OS packages](setup.md#os-packages) |
| **You** (your home directory) | `mise use -g` | tools you want everywhere, see [below](#tools-for-you) |
| **Project** (the git repository) | `mise use` | the exact versions this project needs, see [below](#tools-per-project) |

On a server, the system level is often the only one. Nobody works in a home directory there:
the packages come from `apt`, installed by a playbook.

On your machine, a level lower in the table wins: mise puts your tools in front of the
system's in `PATH`, and the project's tools in front of both.

Prefer the project level. Then a colleague, CI and an AI agent all get the same versions, and
nobody has to ask "which version do you have?".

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
(a `mise.toml` can run commands, so mise asks first) and `mise install` once.

`mise ls` shows what is installed and active. `mise outdated` shows what has a newer version.

## cd switches the tools

mise watches your current directory. When you `cd` into a project, mise reads its `mise.toml`
and puts these versions in front of your `PATH`. When you leave, they are gone:

```console
$ python3 --version
Python 3.12.3                # the system's Python
$ cd ~/projects/infra        # its mise.toml says python = "3.13"
$ python3 --version
Python 3.13.9
$ cd ..
$ python3 --version
Python 3.12.3
```

The project's [environment variables](#environment-variables-and-tasks) come and go the same
way. You never activate anything by hand. This needs `mise activate` in your `~/.bashrc`, see
the [mise docs](https://mise.jdx.dev/getting-started.html).

!!! shellenv "With shellenv"
    shellenv sets this up in `~/.bashrc` for you. It also puts mise's *shims* on `PATH`, see
    the note below.

!!! note "Scripts and agents"
    This happens in your interactive shell. A script or an AI agent that runs `bash -c ...`
    gets the right tool versions only through mise's *shims* on `PATH`, and the shell itself
    does not get the `[env]` variables. Use `mise run` or `mise exec -- <command>` to be sure
    you get both.

## Tools for you

Tools you want everywhere, not only in one project:

```bash
mise use -g node@22
```

The `-g` writes to `~/.config/mise/config.toml`. That file is yours.

!!! shellenv "With shellenv"
    shellenv's own tools are in `~/.config/mise/conf.d/shellenv.toml`. Their versions are
    pinned, and `shellenv update` brings new ones. Do not edit that file.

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
