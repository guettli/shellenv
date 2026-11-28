# Git

Git records every change to your files: who, when, and why. You can go back to any version. With
git, scripts and configs become a shared, reviewed project instead of files on someone's laptop.

## Five minutes of git

```bash
git clone git@github.com:your-org/infra.git   # get a copy of a repository
cd infra
git switch -c fix-ntp-server                   # start a branch for your change
code ntp.conf                                  # change something
git status                                     # what changed?
git diff                                       # show the changes
git add ntp.conf                               # select the change for the next commit
git commit -m "Use the new NTP server"         # save it, with a message
git push                                       # send the branch to GitHub
```

On GitHub, open a **pull request** for your branch (in the terminal: `gh pr create`). A
colleague reviews it, [CI](checks.md#ci) runs the checks, then you merge it into `main`. Before
you start the next change, get the newest `main`:

```bash
git switch main
git pull
```

VS Code shows all of this in the **Source Control** panel (Ctrl-Shift-G): changed files, diffs,
commit and push buttons. Use what you like. Both work on the same repository.

!!! tip "Who are you?"
    git writes your name and email into every commit. `shellenv apply` asks for them if git
    does not know them yet, and stores them with `git config --global` in `~/.gitconfig`.
    Every commit shows `Committing as: <email>` (in the editor, or in the terminal with
    `-m`), so you see which email it uses.

## Git forges { #forges }

Your repositories live on a server with a web interface for pull requests, reviews and CI. The
umbrella term is **git forge** (or git hosting platform). There are many:

| Forge | Note |
| --- | --- |
| [GitHub](https://github.com/) | The biggest. These docs use it as the example. CLI: [`gh`](https://cli.github.com/), installed by shellenv |
| [GitLab](https://about.gitlab.com/) | Cloud or self-hosted. Pull requests are called *merge requests*. CLI: [`glab`](https://gitlab.com/gitlab-org/cli) |
| [Bitbucket](https://bitbucket.org/) | From Atlassian, fits Jira and Confluence |
| [Azure DevOps](https://azure.microsoft.com/products/devops/repos) | From Microsoft, often in Windows companies |
| [Gitea](https://about.gitea.com/) | Small and easy to host yourself |
| [Forgejo](https://forgejo.org/) | Community fork of Gitea. Runs [Codeberg](https://codeberg.org/) |

They all speak git. Clone, branch, commit and push work the same everywhere. Only the web
interface and the CI configuration differ.

The [prompt](prompt.md) shows the state of your repository: branch, changes, ahead or behind.

See the [Pro Git book](https://git-scm.com/book/en/v2) for more, or ask your favorite AI tool.
