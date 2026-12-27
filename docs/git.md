# Git

Git records every change to your files: who, when, and why. You can go back to any version. With
git, scripts and configs become a shared, reviewed project instead of files on someone's laptop.

A **repository** (short: **repo**) is a directory that git tracks: your files plus their whole
history, in the hidden `.git` directory. You clone a repo from a [git forge](#forges) like GitHub,
work in your copy, and push your changes back.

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

## Five minutes of git

Once: log in to GitHub with [`gh`](https://cli.github.com/) (install it with
`mise use -g gh`). Run `gh auth login` and choose SSH. It offers to upload your
[ssh key](ssh.md), or to create one, so `git clone git@github.com:...` and `git push` work.

```bash
git clone git@github.com:your-org/infra.git   # get a copy of a repository
cd infra
git switch -c fix-ntp-server                   # start a branch for your change
code ntp.conf                                  # change something
git status                                     # what changed?
git diff                                       # show the changes
git add ntp.conf                               # select the change for the next commit
git commit -m "Use the new NTP server"         # save it, with a message
git push -u origin fix-ntp-server              # send the branch to GitHub (-u: only the first time)
```

!!! shellenv "With shellenv"
    shellenv sets `push.autoSetupRemote`, so a plain `git push` works also for a new branch
    (git 2.37 or newer, `git --version`).

On GitHub, open a **pull request** for your branch (in the terminal: `gh pr create`). A
colleague reviews it, [CI](ci-cd.md#ci) runs the checks, then you merge it into `main`. Before
you start the next change, get the newest `main`:

```bash
git switch main
git pull
```

`git commit` without `-m` opens an editor for the message: the one in `$VISUAL` or `$EDITOR`.
If both are unset, git on Ubuntu opens nano. Write the message, save, close the file, and git
makes the commit. An empty message stops the commit.

!!! shellenv "With shellenv"
    In the VS Code terminal, `git commit` opens the message in a VS Code tab. Save and close
    the tab to finish. In other terminals it opens [micro](additional-tools.md).

VS Code shows all of this in the **Source Control** panel (Ctrl-Shift-G): changed files, diffs,
commit and push buttons. Use what you like. Both work on the same repository.

git writes your name and email into every commit. Set them once:

```bash
git config --global user.name "Anna Example"
git config --global user.email anna@example.com
```

!!! shellenv "With shellenv"
    - `shellenv apply` asks for your name and email if git does not know them yet.
    - Every commit shows `Committing as: <email>` (in the editor, or in the terminal with
      `-m`), so you see which email it uses.
    - A global git hook checks every commit, see [prek](prek.md).
    - A work email for the repositories of your company's organization on the git forge: see
      [orgs](reference.md#config-file) in the optional config file.

## Compare files with meld { #meld }

[Meld](https://meldmerge.org/) compares files and directories. It shows two or three versions
side by side, and you copy changes from one side to the other with one click. On Ubuntu, also
in WSL, install it with `sudo apt install meld`. In WSL on Windows 11, Linux GUI apps like meld
open in their own window. On native Windows: `winget install Meld.Meld`. For macOS, see
[meldmerge.org](https://meldmerge.org/).

*Meld is my preferred diff tool. — Thomas, author of shellenv*

```bash
meld old.conf new.conf      # compare two files
meld dir-a dir-b            # compare two directories
meld .                      # all changes in this git repository
git difftool                # git diff, but in meld
git mergetool               # fix a merge conflict in meld
```

For `git difftool` and `git mergetool`, tell git to use meld:

```bash
git config --global diff.tool meld
git config --global merge.tool meld
git config --global mergetool.keepBackup false   # no *.orig files after a merge
```

Install meld first. If git is set to meld and meld is missing, `git difftool` fails.

!!! shellenv "With shellenv"
    shellenv's git config already sets these. shellenv does not install meld, because meld is
    a GUI app from your distribution. `shellenv doctor` tells you if meld is missing.

In VS Code, `code -d a b` compares two files, see [VS Code](vscode.md#code-command).

## The git part of the prompt { #prompt }

In a git repository, the [Starship prompt](prompt.md) that shellenv sets up shows the state of
your files in brackets: `[m untracked]`. What the signs mean:

| Sign | Meaning |
| --- | --- |
| `m` | Files are modified, but not added yet |
| `+` | Changes are added (staged) for the next commit |
| `✘` | Files are deleted |
| `untracked` | New files that git does not know yet |
| `ahead` | You have commits that are not pushed |
| `behind` | GitHub has commits that you have not pulled |
| `diverged` | Both: pull first, then push |
| `conflicted` | A merge conflict. Fix the files, then `git add` them |
| `stashes` | You have stashed changes (`git stash list`) |

Signs combine: `[m+ untracked]` means modified, staged and new files. A plain bash prompt shows
no git state.

See the [Pro Git book](https://git-scm.com/book/en/v2) for more, or ask your favorite AI tool.
