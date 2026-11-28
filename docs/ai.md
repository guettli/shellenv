# Working with AI

AI tools write scripts, playbooks and configs in seconds. Vibe coding is fun and fast. It is
also fast at making mistakes. The same environment that helps you also helps the AI, and keeps
you safe from it.

## Why the command line helps

- **AI agents work in the shell.** They run `rg`, `fd`, `git`, `mise run test` like you do.
  Clear, fast tools mean better results.
- **Text files are easy to read and change**, for you and for the AI. A `mise.toml`, a playbook
  or a script says exactly what happens. A click path in a GUI does not.
- **mise tasks name the commands.** `mise run lint` and `mise run test` tell an agent how to
  check its own work.

## Stay in control

- **Read the diff before you commit.** `git diff`, or the Source Control panel in VS Code.
  You commit it, so you own it.
- **Let the checks run.** [prek, betterleaks](checks.md) and [CI](checks.md#ci) catch the
  mistakes of humans and AIs alike. Do not let an agent commit with `--no-verify`.
- **Dry runs first.** `ansible-playbook --check --diff`, `kubectl diff`, `terraform plan`.
  Look at what would change before it changes.
- **Keep secrets out.** Not in prompts, not in commits. Use [`.env`](secrets.md), and give an
  agent test credentials, not production ones.
- **Small steps.** One branch, one change, one pull request. Small diffs are easy to review.

## Which tool?

Use the AI tool your team allows. Most of them work in the terminal, in VS Code, or both.

Ask it to explain, not only to write: "What does this command do?", "Why does this playbook
fail?" It is a patient teacher for everything on these pages.
