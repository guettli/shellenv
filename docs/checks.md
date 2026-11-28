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

shellenv's global hook runs betterleaks anyway. The local betterleaks hook is for colleagues
without shellenv. It scans only staged changes, so [CI](#ci) needs its own scan.

`prek util list-builtins` lists the built-in hooks. Others come from git repositories, for
example [ansible-lint](https://ansible.readthedocs.io/projects/lint/) or
[shellcheck](https://www.shellcheck.net/).

shellenv sets a global git hook, so prek runs in **every** repository that has a config. You do
not need `prek install`.

```bash
prek run --all-files    # check all files, not only the changed ones
```

See the [prek docs](https://prek.j178.dev/) for more, or ask your favorite AI tool.

## betterleaks: no secrets in git { #betterleaks }

[betterleaks](https://github.com/betterleaks/betterleaks) knows what passwords, tokens and keys
look like. shellenv's global git hook runs it on **every** commit, in every repository, also
without a prek config:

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
      - run: prek run --all-files
      - run: betterleaks dir . --redact --no-banner   # secrets in any file
```

CI has no shellenv, so the project's `mise.toml` must list the tools. Run this once in the
project and commit `mise.toml`:

```bash
mise use prek betterleaks
```

The pull request shows the result: a green check mark, or a red cross. **Red means: do not
merge.** Click on it to see the log.

The same idea goes further: tests, `ansible-playbook --check` against a test system, and in the
end the rollout itself.

## GitOps: git decides what runs

GitOps means: the desired state of your systems is in a git repository. A change is a pull
request. After review and a green CI, the merge rolls it out, automatically. Nobody changes
production by hand, so git always tells the truth: what is merged is what runs, and the history
shows who changed what and why. No more changes via ssh, see
[look, don't touch](ssh-and-vim.md#look-dont-touch).

For servers, this can be CI that runs `ansible-playbook` after the merge. For Kubernetes, tools
like [Argo CD](https://argo-cd.readthedocs.io/) and [Flux](https://fluxcd.io/) watch the
repository and apply every change.

See the [GitHub Actions docs](https://docs.github.com/en/actions) for more, or ask your
favorite AI tool.
