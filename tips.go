package main

const tipsText = `What your shell can do now
==========================

History and navigation
  Ctrl-R          Search all commands you ever typed (Atuin). Type a few
                  letters, Enter runs it, Tab puts it on the command line.
  Up arrow        Previous command, as usual.
  z <part>        Jump to a directory you used before: "z proj" -> ~/projects
  Tab             Completion menu. Press Tab again to walk through it.
  **<Tab>         Fuzzy search for files: "cat **<Tab>", "cd **<Tab>"

Files and text
  ll              List files with details (also: la, ls)
  bat <file>      Show a file with syntax highlighting and line numbers
  rg <text>       Search for text in all files below this directory (ripgrep)
  fd <name>       Find files by name
  micro <file>    Simple editor: Ctrl-S saves, Ctrl-Q quits, Ctrl-C/Ctrl-V work
  code .          Open this directory in VS Code
  tldr <command>  Short examples for a command ("tldr tar")
  toClipboard     Copy piped output: "rg -l TODO | toClipboard"
  fromClipboard   Print the clipboard

Git
  gh auth login   Log in to GitHub once (uploads your ssh key)
  gh pr create    Open a pull request for the current branch
  The prompt shows the branch and whether you have changes (m = modified).
  Commits show "Committing as: <email>", so you see which email is used.
  Every commit is checked for secrets (betterleaks), and prek runs the
  hooks of the repository (prek.toml or .pre-commit-config.yaml).

Projects
  mise use <tool>@<version>   Add a tool to the project's mise.toml
  mise use -g <tool>          Install an extra tool for you, e.g. node
  .env                        Secrets of a project. Load it with
                              [env] _.file = ".env" in mise.toml, and add
                              .env to .gitignore
  tmux            Keep programs running after closing the terminal

Your own settings
  ~/.bashrc.local   Your bash settings (aliases, exports, ...)
  ~/.gitconfig      Your git settings (they win over the managed ones)
  shellenv never changes ~/.bashrc.local. It only creates ~/.gitconfig and
  sets your name and email there, if git has none. Do not edit ~/.bashrc.

Keeping it up to date
  shellenv update     Get the newest version and apply it
  shellenv doctor     Check the setup
  shellenv diff       Show what apply would change

Docs: https://guettli.github.io/shellenv/
`
