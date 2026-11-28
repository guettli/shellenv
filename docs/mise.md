# mise

[mise](https://mise.jdx.dev/) installs tools: Python, Node.js, Terraform, kubectl, Ansible and
hundreds more. You choose the version per project. No admin rights, no `sudo`, no conflicts
between projects.

shellenv installs mise for you, and uses it to install all its own tools.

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
(a `mise.toml` can run commands, so mise asks first) and `mise install` once. When you `cd` into the project, mise puts these versions on your `PATH`. When you leave,
they are gone.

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
