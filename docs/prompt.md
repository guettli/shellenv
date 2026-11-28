# The prompt

The prompt is the text in front of your cursor. A good prompt shows where you are and what
state your work is in, before you type the next command.

!!! shellenv "With shellenv"
    shellenv sets up [Starship](https://starship.rs/), configured to show only what matters
    right now. The rest of this page explains that configuration.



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

What the brackets tell you (the git words are explained on the next pages, see [Git](git.md)):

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

!!! shellenv "With shellenv"
    Language versions (Python, Node.js, Go) and the cloud account are switched off, to keep
    the prompt calm. The config is in `~/.config/starship.toml`, which shellenv manages.

See the [Starship docs](https://starship.rs/config/) for more, or ask your favorite AI tool.
