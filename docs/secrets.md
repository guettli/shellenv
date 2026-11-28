# Secrets in .env

Passwords, API tokens and keys must never be in git. Not even for a moment: git keeps the
history, and a deleted secret is still in an old commit. Put them in a `.env` file instead.

## How it works

1. Create `.env` in the project. One variable per line:

    ```bash
    VCENTER_PASSWORD=<your-password>
    NETBOX_TOKEN=<your-token>
    ```

2. Tell git to ignore it. Add this line to `.gitignore`:

    ```text
    .env
    ```

3. Commit a `.env.example` with the names but without the values, so others know what to
   set:

    ```bash
    VCENTER_PASSWORD=
    NETBOX_TOKEN=
    ```

4. Let [mise](mise.md) load it. In the project's `mise.toml`:

    ```toml
    [env]
    _.file = ".env"
    ```

Now, when you `cd` into the project, the variables are set. Your scripts read them like any
other variable: `$NETBOX_TOKEN` in bash, `lookup('env', 'NETBOX_TOKEN')` in Ansible. When you
leave the directory, they are gone.

Check that git really ignores the file:

```bash
git status --ignored    # .env must be listed under "Ignored files"
```

## Two more rules

- **Do not paste secrets into chats**, also not into an AI tool. An AI agent can read the files
  in your project, `.env` too. Keep the real production secrets out of the directories you
  give an agent, and use test credentials there.
- **If a secret was committed anyway**, deleting it is not enough. Change the secret (rotate
  it), then fix the history. [betterleaks](checks.md#betterleaks) stops most of these mistakes
  before the commit.
- **Secrets that must be in git**, for CI and [GitOps](checks.md#gitops-git-decides-what-runs):
  encrypt them with [sops and age](checks.md#sops).

See the [mise environment docs](https://mise.jdx.dev/environments/) for more, or ask your
favorite AI tool.
