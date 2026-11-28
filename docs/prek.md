# prek

Everyone makes mistakes: a typo in a YAML file, a password in a commit, a broken script. Checks
find them for you, automatically, before your colleagues do.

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

The local betterleaks hook scans only staged changes, so [CI](gitops.md#ci) needs its own scan.

`prek util list-builtins` lists the built-in hooks. Others come from git repositories, for
example [ansible-lint](https://ansible.readthedocs.io/projects/lint/) or
[shellcheck](https://www.shellcheck.net/).

```bash
prek install            # once per repository: git runs the hooks from now on
prek run --all-files    # check all files, not only the changed ones
```

!!! shellenv "With shellenv"
    shellenv sets a global git hook, so prek runs in **every** repository that has a config.
    You do not need `prek install`; it even refuses to run, because of the global hook. The
    hook also runs betterleaks on every commit, also without a prek config. So the local
    betterleaks hook above is for colleagues without shellenv.

    This includes repositories you just cloned: on your first commit there, their hooks run
    on your machine. Hooks can run any command. In a repository you do not trust, read its
    `prek.toml` first, or commit with `git commit --no-verify`, which skips the pre-commit and commit-msg
    hooks.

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

!!! note "In an emergency"
    `git commit --no-verify` skips the pre-commit and commit-msg hooks. Use it rarely.
    [CI](gitops.md#ci) runs the checks again anyway.

See [betterleaks.com](https://betterleaks.com) for more, or ask your favorite AI tool.
