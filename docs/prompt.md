# The prompt

The prompt is the text in front of your cursor. A good prompt shows where you are and what
state your work is in, before you type the next command.

!!! shellenv "With shellenv"
    shellenv sets up [Starship](https://starship.rs/), configured to show only what matters
    right now. The rest of this page explains that configuration, in
    `~/.config/starship.toml`.

```text
☸ prod-cluster in infra on 🌱 fix-ntp-server [m untracked]
14:32 ❯
```

| Part | Meaning |
| --- | --- |
| `☸ prod-cluster` | The Kubernetes context `kubectl` talks to. Only shown if you have a kubeconfig. Check it before you run `kubectl delete` |
| `infra` | The directory you are in. Inside a git repository, the path starts at the repository's top directory |
| `🌱 fix-ntp-server` | The git branch. Only shown inside a git repository |
| `[...]` | The state of your files, see [Git](git.md#prompt). No brackets: everything is committed |
| `user@host` | Only on SSH: the machine you are on |
| `14:32` | The time, on the second line. Handy when you scroll back to see when a command ran |
| `❯` | You type here. Green: the last command worked. Red: it failed |

See the [Starship docs](https://starship.rs/config/) for more, or ask your favorite AI tool.
