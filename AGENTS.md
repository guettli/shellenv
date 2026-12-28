# Notes for AI agents

Read [DEVELOPING.md](DEVELOPING.md) first. This file holds the decisions of Thomas (the author)
that are not visible in the code. They are decided: do not reopen them. Thomas sometimes
changes his mind; then update this file in the same pull request.

No Mac? Run commands on a real one (bash 3.2, a fresh HOME like a new Mac, Apple Silicon or
Intel) with `test/macos.sh`, see "Testing on macOS" in DEVELOPING.md. No Windows? Run them on
a real one (Git Bash, MSYS2 UCRT64, PowerShell) with `test/windows.sh`, see "Testing on
Windows". Use them to reproduce bug reports and to check macOS and Windows changes before
merging.

## Who it is for

Datacenter ops colleagues who know only Windows. shellenv gets them to the command line, git,
automation and CI/CD, through VS Code and WSL or native Windows. Since the merge below,
shellenv is also Thomas's own setup (profile `guettli`); guettli/dotfiles only forwards to it.

## Docs style

- English, short sentences, talk to "you". Lines wrapped at about 100 characters.
- Link the upstream docs instead of copying them. Each content page or tool section ends with
  "See ... for more, or ask your favorite AI tool."
- Keep the basics pages short and link well-known introductions for the long version
  (Linux basics: the Ubuntu command line tutorial, MIT's Missing Semester, The Linux Command
  Line book).
- Plain text must be true **without** shellenv. Everything shellenv sets up goes into a
  `!!! shellenv "With shellenv"` box.
- The start page says that the docs are Thomas's personal opinions (signed quote).
- Thomas's opinions are signed quotes, for example
  `*Meld is my preferred diff tool. — Thomas, author of shellenv*`. Not "the best".
- GitHub is the example host. "Git forge" is the umbrella term.
- Page order (mkdocs.yml nav): Start, VS Code, Setup, then the basics. Prev/next links are
  also at the top of each page (`overrides/main.html`).
- Check with `NO_MKDOCS_2_WARNING=1 uvx --from mkdocs-material==9.8.2 mkdocs build --strict`
  (the version in `.github/workflows/pages.yml`).

## Out of scope

Do not add, and do not mention:

- zsh (bash only; saying that macOS starts zsh and shellenv sets up bash is fine). Decided
  again for the merge: dotfiles' zsh support is not ported.
- direnv (mise loads `.env`; it exists only in profile `guettli`, never in the base tools or
  the docs), lazygit (never mention it), PowerShell
- zoxide, tealdeer, bat (removed completely; use `code file` to look at a file)
- a vim page ("pros use vi" is an outdated myth)
- a proxy section, tmux in Linux basics, a "trusted certificates" row
- language versions in the prompt
- an Ansible playbook example (the point is `--check`)
- Terraform as an example
- a git-lfs special case in the hooks (Thomas removed it)

## Decisions

- **Setup:** VS Code first, then Linux, macOS or Windows. Recommend the latest Ubuntu LTS.
  WSL and native Windows (Git Bash, MSYS2) are equal in the code and the docs. On macOS the
  docs say: install Homebrew's bash. Don't offer staying with bash 3.2 (decided 2026-12-28).
  The code keeps working on bash 3.2.
- **No config file needed:** `apply` asks for the git name and email if they are unset and
  stores them in `~/.gitconfig`. The optional `~/.config/shellenv/config.toml` holds only
  `profile` and `[[orgs]]` (`url`, `email`); other keys are an error (no `name`,
  `personal_email`, `shell`). There is no `init` command: the file format is documented in
  README.md and `reference.md#config-file`.
  - A profile (`templates/profiles/<name>/`) appends `shell.sh`, `gitconfig` and
    `starship.toml` to shellenv's bashrc, git config and starship.toml, and writes `mise.toml`
    to `~/.config/mise/conf.d/shellenv-profile.toml` and `direnv.toml` to
    `~/.config/direnv/direnv.toml`.
  - Each org gets `~/.gitconfig-org-<name>` and an `includeIf "hasconfig:remote.*.url:..."`
    in a block marked `shellenv orgs` at the **end** of `~/.gitconfig`. Not in the managed
    `~/.config/git/config`: git reads `~/.gitconfig` later, its `user.email` would win.
    `apply` moves the block back to the end, `doctor` warns. Needs git 2.36.
  - Profile and org files the config no longer asks for are removed like `retiredConfigs`
    (`droppedConfigs`, found through the install cache); `uninstall` removes them all.
- **`~/.bashrc` belongs to the user.** shellenv writes `~/.config/shellenv/bashrc` and adds
  one marked block at the **top** of `~/.bashrc` (at the end, non-interactive shells would
  miss `PATH`). A legacy managed `~/.bashrc` is migrated (`bashrc.go`).
- **Login shells:** `apply` creates `~/.bash_profile` (also loads Homebrew) only if none of
  `~/.bash_profile`, `~/.bash_login`, `~/.profile` exists. When the login shell is not bash
  (zsh on a new Mac), `apply` and `doctor` print `chsh -s <bash>` with a bash listed in
  `/etc/shells`.
- **mise** has three levels, named Root, Home and Project, Root first. shellenv installs its
  tools on the Home level. On servers, Root is often the only level.
- **Git hooks:** a global `core.hooksPath` (`~/.config/git/hooks`).
  - pre-commit runs betterleaks in every repo, then prek if the repo has a config, otherwise
    the repo's own `.git/hooks/pre-commit`.
  - prepare-commit-msg shows the commit email, then runs the repo's own hook.
  - Every other client-side hook (and pre-receive, update, post-receive, post-update) is a
    passthrough to the repo's own hook. Those files are `NoAdopt`: a user's own global hook
    stops `apply` instead of being replaced.
  - `~/.config/git/config` is `NoAdopt` too: git may have written the user's `--global`
    settings there, so `apply` stops and asks to move them to `~/.gitconfig`.
  - prek runs automatically (`prek install` refuses with a global hooksPath). This is
    documented together with `--no-verify`.
- **Git config:** `main` as default branch, `push.autoSetupRemote = true`, meld as
  `diff.tool` and `merge.tool` (meld is not installed; `doctor` warns).
- **Editor:** `code --wait` in the VS Code terminal, otherwise micro, otherwise nano.
- **tmux** is installed (not on Windows) and has a section in `additional-tools.md`.
- **Removed tools** are cleaned up through `retiredConfigs` in `apply.go`.
- **Infrastructure** (GitOps, Kubernetes, sops, the goals) lives in
  [guettli/boring-infra](https://github.com/guettli/boring-infra) since 2026-12-01, with its
  own AGENTS.md. shellenv's `boring-infra.md` explains the basics and links there. There is
  no Bash or Ansible page (removed 2026-12-01); Ansible only for Linux machines you manage
  yourself.
- **CI/CD** (`ci-cd.md`): avoid vendor lock-in: CI calls your own scripts, which you can run
  locally. CD via `ansible-playbook` on servers is called the legacy way; move to Kubernetes
  and GitOps.
- **Bash strict mode** (explained in `ci-cd.md#bash-strict-mode`) uses the full header from
  guettli/bash-strict-mode, with the emoji trap.

## Merging dotfiles into shellenv (started 2026-12-25)

guettli/dotfiles and shellenv are joined into one project: **shellenv**. dotfiles is archived at
the end. Thomas decided:

- shellenv's model stays: `~/.bashrc` belongs to the user, with one block on top.
- A config file (`~/.config/shellenv/config.toml`) is optional. Colleagues never need one. It
  holds `profile` and `orgs` (a work email per git forge organization).
- Profile `guettli` (Thomas's personal settings) stays in the repo. direnv moves from the base
  tools into this profile.
- zsh is dropped. Native Windows (Git Bash, MSYS2) is supported, equal to WSL in code and docs.

One pull request after the other, each reviewed, CI green, squash-merged:

1. Tools first: versions as in dotfiles, atuin from its GitHub releases (aqua has no Intel Mac
   and no Windows arm64 build), tmux only on Linux and macOS. Otherwise `mise install` fails
   in the macOS and Windows CI of the next steps.
2. Release and update like dotfiles: Windows builds (zip), build provenance, an install job
   per OS, actionlint, a Windows `go test` job. Install with
   `mise use -g github:guettli/shellenv`; install.sh stays for Linux, WSL and macOS.
   `update.go` detects how shellenv was installed (`mise upgrade` for mise installs,
   `minimum_release_age`, the zip and mise's junction on Windows), like dotfiles'
   `installedWith` and `updateWithMise`.
3. macOS: code paths, Intel and Apple Silicon CI, `test/macos.sh`.
4. Windows: code paths, CI (Git Bash, MSYS2), `test/windows.sh`.
5. Optional config with profiles and orgs.
6. Take over a dotfiles install with `shellenv apply`:
   - name and `personal_email` go to `~/.gitconfig`; `shell = "zsh"` gets bash, with a note
   - `~/.bashrc.local` and `~/.config/shell/local.sh` keep working (dotfiles told users to put
     their settings there)
   - remove dotfiles' files: `~/.config/mise/conf.d/dotfiles.toml` (else tools are pinned
     twice), `~/.config/shell/{common,profile}.sh`, `~/.config/git/profile`,
     `~/.config/direnv/direnv.toml`, `~/.gitconfig-org-*` (shellenv writes its own),
     `~/.config/dotfiles/config.toml` (imported), the zsh files; use
     `~/.local/state/dotfiles/installed_cache` to tell unmodified files apart
   - remove the dotfiles program if it is still there (`mise unuse -g` of
     `github:guettli/dotfiles` or `go:github.com/guettli/dotfiles`, `~/.local/bin/dotfiles`):
     on Windows, step 7 can't remove it while it runs
   - dotfiles' managed `~/.bashrc` is recognized (its header or `installed_cache`) and
     migrated like shellenv's legacy one, with the shellenv block on top
   - an e2e test: install the last dotfiles release before step 7 (pinned), then
     `shellenv apply`, then `doctor` is clean
   - Done in `dotfiles.go`, e2e in `test/takeover.sh` (Linux and macOS, dotfiles 0.1.32).
     Files that shellenv writes too (`~/.config/git/config`, starship, ...) are removed when
     unchanged, so shellenv writes its own; the user's version from before dotfiles moves to
     shellenv's backup. Edited files stay, like `retiredConfigs`. `~/.config/dotfiles` moves
     to shellenv's backup once nothing else is left. shellenv's bashrc loads
     `~/.config/shell/local.sh` for everyone. Profile `guettli` puts `~/go/bin` on `PATH`
     (dotfiles had it in the base). `~/.antidote` (dotfiles' zsh plugin manager) stays.
     Parts of dotfiles' config that shellenv rejects (an invalid org) are left out with a
     warning, the rest is imported. dotfiles' `~/.bash_profile` is replaced by shellenv's, not
     removed (a later `~/.profile` would win).
     Only real traces count as a dotfiles install (its program, `installed_cache`, its
     `~/.bashrc`, a `config.toml` with only dotfiles' keys): a `~/.config/dotfiles` repository
     of one's own is left alone. A file dotfiles wrote and the user edited is saved aside with a
     time stamp, never adopted as the user's original.
7. Last dotfiles release: `dotfiles apply` switches to shellenv automatically. It deploys
   none of its own files any more. It installs shellenv with
   `mise use -g github:guettli/shellenv@<version>` (the explicit version gets past
   `minimum_release_age`, like dotfiles' release job),
   runs it via `mise exec -- shellenv apply` (step 6 takes over), then removes the dotfiles
   install (`mise unuse` of `github:` or `go:`, `~/.local/bin/dotfiles`). On Windows a
   running program can't be removed: `shellenv apply` removes it on its next run.
   `dotfiles update` installs this release, then does the same.
   - `shellenv apply` must not run on a fleet machine before this release is out: the timer's
     dotfiles 0.1.32 would write its files again on every run, and fail on
     `~/.config/git/config`.
   - The sandbox fleet runs `go run github.com/guettli/dotfiles@latest apply` from a timer
     with `profile = "guettli"`. Nothing is installed there, so every run only forwards to
     `shellenv apply`. Check one sandbox first. Then the infra repo switches the timer to
     shellenv and deploys `~/.config/shellenv/config.toml` instead of the dotfiles one
     (otherwise each run imports and deletes it, and the next deploy puts it back).
   - Then archive dotfiles.
   - Done: dotfiles v0.1.33 released 2026-12-27. The fleet switched with gitops#1419 (seats run
     bash, a `shellenv-apply` timer). Archiving dotfiles is up to Thomas.
8. Docs: Setup for macOS and native Windows. Done.

## Workflow

1. Work on a branch. Before pushing: `gofmt -l .` is empty, `go test ./...` passes, and for
   docs changes the strict mkdocs build passes. Then open a pull request.
2. A subagent (or a second agent) reviews the diff before every merge. Fix what it finds.
   The reviews keep catching real bugs.
3. CI must be green. Check the exit code of `gh pr checks`; a pipe like
   `gh pr checks N | cut ...` hides a failure. A failed `apt-get` in the Ubuntu container is
   usually a network problem on the runner: rerun the job.
4. Squash-merge to main. Every merge to main that passed CI and changes the program is
   released as the next patch version; docs, tests and CI-only changes are not. Thomas pushes
   `v*` tags for minor or major versions himself; agents never push tags.
