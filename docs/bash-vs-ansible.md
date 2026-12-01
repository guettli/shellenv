# Bash or Ansible?

Both automate your work. They are good at different jobs. Both turn your
[post-its](ssh.md#look-dont-touch) ("TODO, automate: ...") into something you can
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
# Bash Strict Mode: https://github.com/guettli/bash-strict-mode
trap 'echo -e "\n🤷 🚨 🔥 Warning: A command has failed. Exiting the script. Line was ($0:$LINENO): $(sed -n "${LINENO}p" "$0" 2>/dev/null || true) 🔥 🚨 🤷 "; exit 3' ERR
set -Eeuo pipefail
```

`set -Eeuo pipefail` stops the script at the first error, at an unset variable, and at a failed
command in a pipe. When a command fails, the `trap` prints the line and exits with code 3. See
[bash-strict-mode](https://github.com/guettli/bash-strict-mode) for why. Check your scripts with [shellcheck](https://www.shellcheck.net/).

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

Ansible is for Linux machines that you manage yourself. The final goal is Kubernetes, where
[Cluster API](https://guettli.github.io/boring-infra/kubernetes/#cluster-api) manages the
machines and you need Ansible less and less.

Install Ansible with [mise](mise.md), in the project that uses it:

```bash
mise use -g uv               # once: mise uses uv to install Python tools
mise use pipx:ansible-core   # ansible, ansible-playbook, ansible-galaxy, ...
```

`ansible-core` has the commands and the basic modules. Install the collections you need with
`ansible-galaxy`, for example `ansible-galaxy collection install community.general`.

See the [Ansible docs](https://docs.ansible.com/) for more, or ask your favorite AI tool.
