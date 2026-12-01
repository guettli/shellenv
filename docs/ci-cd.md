# CI/CD

**CI** (continuous integration) checks every change. **CD** (continuous deployment) rolls it
out. Together, a merged pull request is the only way a change reaches production.

## CI: the same checks on GitHub { #ci }

CI runs the checks again on a server, for every push and every pull
request. It catches what the local hooks missed: a commit with `--no-verify`, an edit in the
GitHub web UI, a colleague without prek installed.

On GitHub, this is [GitHub Actions](https://docs.github.com/en/actions). A workflow is a YAML
file in `.github/workflows/`:

```yaml
# .github/workflows/checks.yml
name: checks
on: [push, pull_request]
jobs:
  checks:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - uses: jdx/mise-action@v5   # installs the tools from the project's mise.toml
      - run: ./scripts/check.sh
```

```bash
#!/usr/bin/env bash
# scripts/check.sh: all checks. Runs in CI and on your machine.
# Bash Strict Mode: https://github.com/guettli/bash-strict-mode
trap 'echo -e "\n🤷 🚨 🔥 Warning: A command has failed. Exiting the script. Line was ($0:$LINENO): $(sed -n "${LINENO}p" "$0" 2>/dev/null || true) 🔥 🚨 🤷 "; exit 3' ERR
set -Eeuo pipefail

prek run --all-files
betterleaks dir . --redact --no-banner   # secrets in any file
```

Make it executable once, git keeps that: `chmod +x scripts/check.sh`.

The first lines are *Bash strict mode*. Start every script with them.
`set -Eeuo pipefail` stops the script at the first error, at an unset variable, and at a failed
command in a pipe. When a command fails, the `trap` prints the line and exits with code 3. See
[bash-strict-mode](https://github.com/guettli/bash-strict-mode) for why. Check your scripts
with [shellcheck](https://www.shellcheck.net/).
{ #bash-strict-mode }

!!! tip "Avoid vendor lock-in"
    Keep the workflow short. It only installs the tools and calls your own scripts. The real
    work is in the scripts, in the repository:

    - You run and test them on your machine: `./scripts/check.sh`. No push-and-wait.
    - Moving to GitLab CI, Forgejo Actions or anything else means changing a few lines.

CI starts on an empty machine, so the project's `mise.toml` must list the tools. Run this
once in the project and commit `mise.toml`:

```bash
mise use prek betterleaks
```

The pull request shows the result: a green check mark, or a red cross. **Red means: do not
merge.** Click on it to see the log. Add more to the script over time: tests, and
`ansible-playbook --check` against a test system (it shows what would change, and changes
nothing).

See the [GitHub Actions docs](https://docs.github.com/en/actions) for more, or ask your
favorite AI tool.

## CD: from git to production { #cd }

CD rolls out what is merged, automatically:

- **Servers:** CI runs `ansible-playbook` after the merge. Then CI has SSH access to your
  servers: protect it like production. This is the legacy way. Try to move to Kubernetes and
  [GitOps](boring-infra.md).
- **Kubernetes:** [Flux](https://fluxcd.io/) or [Argo CD](https://argo-cd.readthedocs.io/)
  run in the cluster, watch the repository and apply every change. They *pull* from git.

See the [Flux docs](https://fluxcd.io/flux/) and the
[Argo CD docs](https://argo-cd.readthedocs.io/) for more, or ask your favorite AI tool.
