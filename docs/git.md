# Git and the prompt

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

## Log in to GitHub { #github-login }

GitHub must know you before you can clone private repositories or push. shellenv installs
[gh](https://cli.github.com/), the GitHub CLI. Log in once:

```bash
gh auth login
```

Choose **SSH**. gh offers to upload your public key (`~/.ssh/id_ed25519.pub`, see
[ssh](ssh-and-vim.md#ssh)) to your GitHub account, or to create one. Say yes.

If your company uses single sign-on, the key also needs access to the organization: on GitHub,
go to Settings, **SSH and GPG keys**, and click **Configure SSO** next to the key. Without that,
`git push` is refused, and the error shows the link.

gh does more: `gh pr create`, `gh pr checks` (is [CI](checks.md#ci) green?), `gh repo clone`.

See the [gh manual](https://cli.github.com/manual/) for more, or ask your favorite AI tool.

## Your prompt

The prompt is the text in front of your cursor. shellenv uses
[Starship](https://starship.rs/). It shows only what matters right now:

```text
☸ prod-cluster in infra on 🌱 fix-ntp-server [m untracked]
14:32 ❯
```

| Part | Meaning |
| --- | --- |
| `☸ prod-cluster` | The Kubernetes context `kubectl` talks to. Only shown if you have a kubeconfig. Check it before you run `kubectl delete` |
| `infra` | The directory you are in. Inside a git repository, the path starts at the repository's top directory |
| `🌱 fix-ntp-server` | The git branch. Only shown inside a git repository |
| `[...]` | The state of your files, see below. No brackets: everything is committed |
| `user@host` | Only on SSH: the machine you are on |
| `14:32` | The time, on the second line. Handy when you scroll back to see when a command ran |
| `❯` | You type here. Green: the last command worked. Red: it failed |

What the brackets tell you:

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

Signs combine: `[m+ untracked]` means modified, staged and new files.

Language versions (Python, Node.js, Go) and the cloud account are switched off, to keep the
prompt calm. The config is in `~/.config/starship.toml`, which shellenv manages.

See the [Starship docs](https://starship.rs/config/) for more, or ask your favorite AI tool.
