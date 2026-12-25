# Developing shellenv

This is about improving shellenv itself. To use shellenv, read the
[docs](https://guettli.github.io/shellenv/) instead.

A small Go program embeds the files in [`templates/`](templates) with `go:embed`.

AI agents: also read [AGENTS.md](AGENTS.md). It holds the decisions behind the docs and
the code.

```bash
git clone git@github.com:guettli/shellenv.git
cd shellenv
go test ./...
go run . diff
go run . apply
```

- `test/e2e.sh` installs everything into a fresh machine. CI runs it in Ubuntu and Fedora
  containers and on macOS (Apple Silicon and Intel).
- `test/macos.sh` runs a script on a fresh Mac, see [Testing on macOS](#testing-on-macos).
- The docs are in [`docs/`](docs) ([MkDocs Material](https://squidfunk.github.io/mkdocs-material/)).
  Preview them with `uvx --from mkdocs-material mkdocs serve`.
- Every push to main that changes the program is released: it gets the next patch version and
  [GoReleaser](https://goreleaser.com/) builds the binaries. Push a `v*` tag yourself for a
  minor or major version.
- [Renovate](renovate.json5) bumps the pinned tool versions weekly, 14 days after a release.

## Testing on macOS

No Mac needed: `test/macos.sh` runs a script on a fresh one (a GitHub Actions runner, workflow
[`macos.yml`](.github/workflows/macos.yml)) and prints its output. `$SHELLENV_REF` is the
commit of the branch, which must be pushed.

```bash
cat >/tmp/mac.sh <<'SH'
set -eux
curl -fsSL https://mise.run | sh
export PATH="$HOME/.local/bin:$PATH"
mise use -g go "go:github.com/guettli/shellenv@$SHELLENV_REF"
git config --global user.name "Test User"
git config --global user.email test@example.com
mise exec -- shellenv apply </dev/null
bash -lic 'shellenv doctor' || true   # a new Terminal window; doctor exits 1 on problems
SH
test/macos.sh -s zsh /tmp/mac.sh               # login shell /bin/zsh, like a new Mac
test/macos.sh /tmp/mac.sh                      # login shell /bin/bash (3.2)
test/macos.sh -H runner /tmp/mac.sh            # the runner's HOME and environment (Homebrew, ...)
test/macos.sh -a intel /tmp/mac.sh             # an Intel Mac instead of Apple Silicon
test/macos.sh --ssh /tmp/mac.sh                # then an SSH session (tmate) for you
```

The Mac (Apple Silicon, or Intel with `-a intel`) starts like a new Mac: an empty HOME, only
the system PATH and almost no environment variables, without mise or Homebrew, so install mise
first. `-s` makes `/bin/zsh` or `/bin/bash` the login shell and runs the script with it. A
Terminal window starts a login shell: `bash -lic '...'`. Unlike on a new Mac, the Xcode
Command Line Tools are installed (`git`, `cc`, `make`).

A run takes about 2 to 4 minutes. Each run is a new machine: nothing carries over. The workflow
file must be on the branch: a branch made before it existed can't run it.

With `--ssh`, the log of the step "SSH session (tmate)" shows the `ssh` command. Only the SSH
keys on the GitHub profile of the account `gh` is logged in as get in (the run fails if it has
none). The session ends when you exit the shell, `touch continue`, or after the job's 90 minute
timeout; the script's output is printed after that. The session has the runner's HOME, not the
fresh one the script had.
