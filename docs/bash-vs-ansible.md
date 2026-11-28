# Bash or Ansible?

Both automate your work. They are good at different jobs. Both turn your
[post-its](ssh-and-vim.md#look-dont-touch) ("TODO, automate: ...") into something you can
repeat and review.

## Bash

A bash script is the commands you would type, saved in a file. Use it when:

- the job is small, or runs on one machine
- you read it top to bottom and understand it
- it glues other tools together: `rg`, `curl`, `kubectl`, `jq`

Start every script in strict mode, so it stops at the first error instead of running on with
wrong data:

```bash
#!/usr/bin/env bash
set -Eeuo pipefail
```

See [bash-strict-mode](https://github.com/guettli/bash-strict-mode) for why, and for a good
error handler. Check your scripts with [shellcheck](https://www.shellcheck.net/).

## Ansible

[Ansible](https://docs.ansible.com/) describes the **state** you want, not the steps: "this
package is installed", "this file has this content", "this service runs". It connects to the
machines with SSH (or WinRM for Windows) and changes only what is different. Run it twice: the
second run changes nothing. That is called *idempotent*.

Use it when:

- the job runs on many machines
- you want the same result every time, also on a machine that is half done
- colleagues should read *what* the result is, not *how* to get there

**The big benefit: `--check`.** Before you touch production, ask Ansible what it would do:

```bash
ansible-playbook site.yml --check --diff
```

`--check` changes nothing. `--diff` shows every line that would change. A bash script cannot
tell you this: it can only run.

## Rule of thumb

Start with bash for a quick job. When it grows past one screen, runs on more than a few
machines, or must be safe to run again, move it to Ansible.

Install Ansible with [mise](mise.md), in the project that uses it:

```bash
mise use -g uv               # once: mise uses uv to install Python tools
mise use pipx:ansible-core   # ansible, ansible-playbook, ansible-galaxy, ...
```

`ansible-core` has the commands and the basic modules. Install the collections you need with
`ansible-galaxy`, for example `ansible-galaxy collection install community.general`.

See the [Ansible docs](https://docs.ansible.com/) for more, or ask your favorite AI tool.
