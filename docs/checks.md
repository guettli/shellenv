# Checks and CI

Everyone makes mistakes: a typo in a YAML file, a password in a commit, a broken script. Checks
find them for you, automatically, before your colleagues do.

## prek: checks on every commit

[prek](https://prek.j178.dev/) runs checks ("hooks") when you `git commit`. If a check fails,
the commit stops and you see why. Some hooks fix the problem for you: then run `git add` and
commit again.

The hooks are listed in `prek.toml` in the repository (prek also reads the older
`.pre-commit-config.yaml`):

```toml
# Hooks built into prek: nothing to download.
[[repos]]
repo = "builtin"
hooks = [
  { id = "trailing-whitespace" },
  { id = "end-of-file-fixer" },
  { id = "check-yaml" },
  { id = "check-added-large-files" },
]

# Hooks you define yourself, here betterleaks.
[[repos]]
repo = "local"
hooks = [
  {
    id = "betterleaks",
    name = "betterleaks (secrets)",
    entry = "betterleaks git --pre-commit --staged --redact --verbose",
    language = "system",
    pass_filenames = false,
  },
]
```

The local betterleaks hook scans only staged changes, so [CI](#ci) needs its own scan.

`prek util list-builtins` lists the built-in hooks. Others come from git repositories, for
example [ansible-lint](https://ansible.readthedocs.io/projects/lint/) or
[shellcheck](https://www.shellcheck.net/).

```bash
prek install            # once per repository: git runs the hooks from now on
prek run --all-files    # check all files, not only the changed ones
```

!!! shellenv "With shellenv"
    shellenv sets a global git hook, so prek runs in **every** repository that has a config.
    You do not need `prek install`. The hook also runs betterleaks on every commit, also
    without a prek config. So the local betterleaks hook above is for colleagues without
    shellenv.

See the [prek docs](https://prek.j178.dev/) for more, or ask your favorite AI tool.

## betterleaks: no secrets in git { #betterleaks }

[betterleaks](https://github.com/betterleaks/betterleaks) knows what passwords, tokens and keys
look like. Before a commit, it scans the staged changes:

```bash
betterleaks git --pre-commit --staged --redact
```

If it finds something, the commit stops. Move the secret to [`.env`](secrets.md), then commit
again.

Is it a false alarm, for example a test key? Add the comment `betterleaks:allow` to that line,
or list the finding in a `.betterleaksignore` file.

Scan a whole repository, with its history:

```bash
betterleaks git .
```

See [betterleaks.com](https://betterleaks.com) for more, or ask your favorite AI tool.

!!! note "In an emergency"
    `git commit --no-verify` skips all hooks. Use it rarely. CI runs the checks again anyway.

## CI: the same checks on GitHub { #ci }

CI (continuous integration) runs the checks again on a server, for every push and every pull
request. It catches what the local hooks missed: a commit with `--no-verify`, an edit in the
GitHub web UI, a colleague without shellenv.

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

!!! tip "Avoid vendor lock-in"
    Keep the workflow short. It only installs the tools and calls your own scripts. The real
    work is in the scripts, in the repository:

    - You run and test them on your machine: `./scripts/check.sh`. No push-and-wait.
    - Moving to GitLab CI, Forgejo Actions or anything else means changing a few lines.

CI has no shellenv, so the project's `mise.toml` must list the tools. Run this once in the
project and commit `mise.toml`:

```bash
mise use prek betterleaks
```

The pull request shows the result: a green check mark, or a red cross. **Red means: do not
merge.** Click on it to see the log.

The same idea goes further: tests, `ansible-playbook --check` against a test system, and in the
end the rollout itself: that is [GitOps](gitops.md).

See the [GitHub Actions docs](https://docs.github.com/en/actions) for more, or ask your
favorite AI tool.
