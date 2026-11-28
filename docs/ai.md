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
- **Write it down in `AGENTS.md`.** Agents read this file in the repository's top directory
  (Claude Code reads `CLAUDE.md`, which can just say `@AGENTS.md`). Put in what a new colleague
  needs: "Run `mise run lint` and `mise run test` before you say you are done. Never commit
  with `--no-verify`."

## Stay in control

- **Read the diff before you commit.** `git diff`, or the Source Control panel in VS Code.
  You commit it, so you own it.
- **Let the checks run.** [prek, betterleaks](prek.md) and [CI](gitops.md#ci) catch the
  mistakes of humans and AIs alike. Do not let an agent commit with `--no-verify`.
- **Dry runs first.** `ansible-playbook --check --diff`, `kubectl diff -f app.yaml`,
  `rsync --dry-run`. Look at what would change before it changes.
- **Keep secrets out.** Not in prompts, not in commits. Use [`.env`](secrets.md), and give an
  agent test credentials, not production ones.
- **Small steps.** One branch, one change, one pull request. Small diffs are easy to review.

## Which tool?

Use the AI tool your team allows. Most of them work in the terminal, in VS Code, or both.

Ask it to explain, not only to write: "What does this command do?", "Why does this playbook
fail?" It is a patient teacher for everything on these pages.

## Vibe coding from your phone { #from-your-phone }

An agent can work for an hour while you are in a meeting. With
[Claude Code](https://code.claude.com/docs/en/setup), you can start it on a Linux machine and
follow it, answer its questions and give the next task from the Claude app on your phone.

!!! danger "Only on a machine you can throw away"
    `--dangerously-skip-permissions` lets the agent run every command without asking you. Use
    it only on a dev VM or a container that has no production access, no important credentials,
    and nothing you cannot rebuild. Never on a production server, never on your laptop. Claude
    Code refuses to run in this mode as root.

1. Log in to the dev VM and start [tmux](https://github.com/tmux/tmux/wiki), so the agent keeps running when
   the ssh connection drops:

    ```bash
    ssh devbox
    tmux new -s agent
    ```

2. [Install Claude Code](https://code.claude.com/docs/en/setup), go to the project, and start it:

    ```bash
    cd ~/projects/infra
    claude --dangerously-skip-permissions
    ```

    The first start asks you to log in. The server has no browser: open the login URL it shows
    on your laptop, and paste the code back into the terminal.

3. In Claude Code, type `/remote-control` and confirm. Type it again to see the link and a QR
   code.
4. On your phone, scan the QR code, or open the Claude app and tap **Code**: the session is in
   the list.
5. Leave tmux with Ctrl-B then D, and close ssh. The agent keeps working. Later,
   `ssh devbox` and `tmux attach -t agent` bring the terminal back.

The agent still works in git: it commits on a branch, and you read the diff and the pull request
before anything gets merged. Remote Control needs a paid Claude plan and a login with your
claude.ai account, not an API key. On Team and Enterprise plans, an admin must allow it.

See the [Remote Control docs](https://code.claude.com/docs/en/remote-control) and
[permission modes](https://code.claude.com/docs/en/permission-modes) for more, or ask your
favorite AI tool.
