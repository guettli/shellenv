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
  containers and on macOS.
- The docs are in [`docs/`](docs) ([MkDocs Material](https://squidfunk.github.io/mkdocs-material/)).
  Preview them with `uvx --from mkdocs-material mkdocs serve`.
- Every push to main that changes the program is released: it gets the next patch version and
  [GoReleaser](https://goreleaser.com/) builds the binaries. Push a `v*` tag yourself for a
  minor or major version.
- [Renovate](renovate.json5) bumps the pinned tool versions weekly, 14 days after a release.
