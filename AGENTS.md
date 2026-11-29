# Notes for AI agents

Read [DEVELOPING.md](DEVELOPING.md) first. This file holds the decisions of Thomas (the author)
that are not visible in the code. They are decided: do not reopen them. Thomas sometimes
changes his mind; then update this file in the same pull request.

## Who it is for

Datacenter ops colleagues who know only Windows. shellenv gets them to the command line, git,
automation, CI/CD and GitOps, through WSL and VS Code. guettli/dotfiles is Thomas's own
setup; shellenv is the fork for colleagues. Both manage `~/.bashrc` and
`~/.config/git/config`, so only one may run on a machine.

## Docs style

- English, short sentences, talk to "you". Lines wrapped at about 100 characters.
- Link the upstream docs instead of copying them. Each page or tool section ends with
  "See ... for more, or ask your favorite AI tool."
- Plain text must be true **without** shellenv. Everything shellenv sets up goes into a
  `!!! shellenv "With shellenv"` box.
- Thomas's opinions are signed quotes, for example
  `*Meld is my preferred diff tool. — Thomas, author of shellenv*`. Not "the best".
- GitHub is the example host. "Git forge" is the umbrella term.
- Page order (mkdocs.yml nav): Start, VS Code, Setup, then the basics. Prev/next links are
  also at the top of each page (`overrides/main.html`).
- Check with `NO_MKDOCS_2_WARNING=1 uvx --from mkdocs-material mkdocs build --strict`.

## Out of scope

Do not add, and do not mention:

- zsh (bash only), direnv (mise loads `.env`), lazygit (never mention it), PowerShell
- zoxide, tealdeer (removed completely), a vim page ("pros use vi" is an outdated myth)
- a proxy section, tmux in Linux basics, a "trusted certificates" row
- language versions in the prompt
- an Ansible playbook example (the point is `--check`)
- Terraform as an example (serious-infra.md says: no Terraform)
- a git-lfs special case in the hooks (Thomas removed it)

## Decisions

- **Setup:** VS Code first, then Linux, macOS (nice to have, less tested) or Windows via WSL
  (the only Windows path). Recommend the latest Ubuntu LTS.
- **No config file:** `apply` asks for the git name and email if they are unset.
- **`~/.bashrc` belongs to the user.** shellenv writes `~/.config/shellenv/bashrc` and adds
  one marked block at the **top** of `~/.bashrc` (at the end, non-interactive shells would
  miss `PATH`). A legacy managed `~/.bashrc` is migrated (`bashrc.go`).
- **Login shells:** `apply` creates `~/.bash_profile` (also loads Homebrew) only if none of
  `~/.bash_profile`, `~/.bash_login`, `~/.profile` exists. `install.sh` prints `chsh` with a
  bash listed in `/etc/shells`.
- **mise** has three levels, named Root, Home and Project, Root first. On servers, Root is
  often the only level.
- **Git hooks:** a global `core.hooksPath` (`~/.config/git/hooks`).
  - pre-commit runs betterleaks in every repo, then prek if the repo has a config, otherwise
    the repo's own `.git/hooks/pre-commit`.
  - Every other hook is a passthrough to the repo's own hook. Those files are `NoAdopt`: a
    user's own global hook stops `apply` instead of being replaced.
  - prek runs automatically (`prek install` refuses with a global hooksPath). This is
    documented together with `--no-verify`.
- **Git config:** `main` as default branch, `push.autoSetupRemote = true`, meld as
  `diff.tool` and `merge.tool` (meld is not installed; `doctor` warns).
- **Editor:** `code --wait` in the VS Code terminal, otherwise micro, otherwise nano.
- **tmux** is installed and has a section in `additional-tools.md`.
- **Removed tools** are cleaned up through `retiredConfigs` in `apply.go`.
- **Infrastructure:** the goal is Kubernetes: k3s for a single machine, RKE2 with Cilium for
  real clusters, Cluster API in the long run. Ansible only for Linux machines you manage
  yourself. Secrets: sops with an age key in `.env`, which must be in `.gitignore`.
- **CI/CD and GitOps** share one page. Avoid vendor lock-in: CI calls your own scripts, which
  you can run locally.
- **serious-infra.md** holds Thomas's rules (disposable nodes, weekly reboots, no forced
  drain, pre-rendered YAML for Flux/Argo, no service mesh, VMs only via KubeVirt). Do not
  soften them.
- **Bash strict mode** uses the full header from guettli/bash-strict-mode, with the emoji
  trap.

## Workflow

1. Work on a branch, open a pull request.
2. A subagent (or a second agent) reviews the diff before every merge. Fix what it finds.
   The reviews keep catching real bugs.
3. CI must be green. Check the exit code of `gh pr checks`; a pipe like
   `gh pr checks N | cut ...` hides a failure. A failed `apt-get` in the Ubuntu container is
   usually a network problem on the runner: rerun the job.
4. Squash-merge to main. Every merge that changes the program is released automatically as
   the next patch version; docs-only changes produce no release. Thomas tags minor versions
   himself.
