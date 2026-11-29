# CI/CD and GitOps

**CI** (continuous integration) checks every change. **CD** (continuous deployment) rolls it
out. **GitOps** means: git decides what runs. Together, a merged pull request is the only way a
change reaches production.

## CI: the same checks on GitHub { #ci }

CI runs the checks again on a server, for every push and every pull
request. It catches what the local hooks missed: a commit with `--no-verify`, an edit in the
GitHub web UI, a colleague without prek installed.

On GitHub, this is [GitHub Actions](https://docs.github.com/en/actions). A workflow is a YAML
file in `.github/workflows/`:

```yaml
# .github/workflows/checks.yml
name: checks
on: [push, pull_request]
jobs:
  checks:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - uses: jdx/mise-action@v5   # installs the tools from the project's mise.toml
      - run: ./scripts/check.sh
```

```bash
#!/usr/bin/env bash
# scripts/check.sh: all checks. Runs in CI and on your machine.
# Bash Strict Mode: https://github.com/guettli/bash-strict-mode
trap 'echo -e "\n🤷 🚨 🔥 Warning: A command has failed. Exiting the script. Line was ($0:$LINENO): $(sed -n "${LINENO}p" "$0" 2>/dev/null || true) 🔥 🚨 🤷 "; exit 3' ERR
set -Eeuo pipefail

prek run --all-files
betterleaks dir . --redact --no-banner   # secrets in any file
```

Make it executable once, git keeps that: `chmod +x scripts/check.sh`.

!!! tip "Avoid vendor lock-in"
    Keep the workflow short. It only installs the tools and calls your own scripts. The real
    work is in the scripts, in the repository:

    - You run and test them on your machine: `./scripts/check.sh`. No push-and-wait.
    - Moving to GitLab CI, Forgejo Actions or anything else means changing a few lines.

CI starts on an empty machine, so the project's `mise.toml` must list the tools. Run this
once in the project and commit `mise.toml`:

```bash
mise use prek betterleaks
```

The pull request shows the result: a green check mark, or a red cross. **Red means: do not
merge.** Click on it to see the log. Add more to the script over time: tests, and
`ansible-playbook --check` against a test system.

See the [GitHub Actions docs](https://docs.github.com/en/actions) for more, or ask your
favorite AI tool.

## CD: from git to production { #cd }

CD rolls out what is merged, automatically:

- **Servers:** CI runs `ansible-playbook` after the merge. Then CI has SSH access to your
  servers: protect it like production.
- **Kubernetes:** [Flux](https://fluxcd.io/) or [Argo CD](https://argo-cd.readthedocs.io/) run
  in the cluster, watch the repository and apply every change. They *pull* from git.

## GitOps: git decides what runs { #gitops }

The desired state of your systems is in a git repository. Nobody changes production by hand,
so git always tells the truth: what is merged is what runs, and the history shows who changed
what and why. No more changes via ssh, see [look, don't touch](ssh.md#look-dont-touch).

With Flux or Argo CD, CI only builds and checks. It does not run `kubectl apply`, and it has no
credentials for the cluster. It may render YAML and commit it to the pull request branch, see
[rendered manifests](serious-infra.md#the-goals).

Protect `main`: nobody pushes to it directly, not even admins. Every change needs a pull request,
and the pull request needs green CI and a review. On GitHub, a ruleset for `main` does this
(**Settings**, **Rules**, **Rulesets**).

See the [Flux docs](https://fluxcd.io/flux/) and the
[Argo CD docs](https://argo-cd.readthedocs.io/) for more, or ask your favorite AI tool.

## Kubernetes, even on a single machine { #kubernetes }

Do you run services in containers? Use Kubernetes, even if you have only one machine. It is
much better than Docker or Podman with a few scripts around them:

- **You describe the state, Kubernetes keeps it.** YAML files say what should run. That is
  exactly what GitOps needs: Flux or Argo CD apply them from the repository.
- **It heals itself.** A crashed container is restarted, a failed health check takes it out of
  traffic, an update rolls out without downtime.
- **One way for everything.** The same `kubectl`, the same manifests and Helm charts work on
  one machine and on a big cluster. Certificates, ingress and monitoring come as ready-made
  packages.

For a single machine, use [k3s](https://k3s.io/): one small binary, a complete Kubernetes,
ready for production. Install it on the server with Ansible, not by hand
([look, don't touch](ssh.md#look-dont-touch)), for example with
[k3s-ansible](https://github.com/k3s-io/k3s-ansible).

On your machine:

1. `mise use -g kubectl` installs `kubectl`.
2. Copy the kubeconfig from the server. Only root can read it, so copy it with `sudo` first:

    ```bash
    ssh -t server 'sudo install -m 600 -o "$USER" /etc/rancher/k3s/k3s.yaml ~/k3s.yaml'
    mkdir -p ~/.kube
    scp server:k3s.yaml ~/.kube/config    # overwrites an existing config
    ssh server rm k3s.yaml
    ```

    In that file, change `127.0.0.1` to the server's name.
3. Give the cluster a name: `kubectl config rename-context default prod`.

Now `kubectl get nodes` talks to the server, and the [prompt](prompt.md) shows `☸ prod`.

For a real cluster with several machines, use [RKE2](https://docs.rke2.io/) with
[Cilium](https://cilium.io/) as the network plugin (`cni: cilium` in RKE2's
`/etc/rancher/rke2/config.yaml`). RKE2 comes from the same people as k3s and works the same
way, with a stronger focus on security.

Docker and Podman are still fine to build images and to try something locally.

### The goal: Kubernetes all the way { #cluster-api }

The final goal is Kubernetes. You need Ansible only as long as you manage Linux machines
yourself: the operating system, the packages, k3s or RKE2 on top.

In the long run, let [Cluster API](https://cluster-api.sigs.k8s.io/) manage the Kubernetes
nodes. A node is then a YAML object in git, like a deployment: Cluster API creates the machine,
upgrades it, and replaces it when it breaks. Nobody logs in to a node, and nobody patches it by
hand. A broken or outdated node is not repaired: it is replaced.

How that looks in full: [Serious infrastructure](serious-infra.md).

See the [k3s docs](https://docs.k3s.io/), the [RKE2 docs](https://docs.rke2.io/), the
[Cluster API book](https://cluster-api.sigs.k8s.io/) and the
[Kubernetes docs](https://kubernetes.io/docs/home/) for more, or ask your favorite AI tool.

## Secrets in git: sops and age { #sops }

GitOps needs secrets, too: the database password for the playbook, the API key for an app.
They cannot stay only in your [`.env`](secrets.md), because CI and Flux need them. So you
commit them, but encrypted:

- [sops](https://getsops.io/) encrypts the values in YAML, JSON or `.env` files. The keys stay
  readable, so a diff still shows *which* secret changed.
- [age](https://age-encryption.org/) is the key: a short, modern alternative to GPG.

```bash
mise use sops age        # install both for this project
age-keygen               # prints a new key pair
```

The output has two parts. The **public key** (`age1...`) may be in git: everyone can encrypt
with it. The **private key** (`AGE-SECRET-KEY-1...`) decrypts. Never commit it.

1. Put the private key into the project's `.env`. If the project's `mise.toml` has
   `_.file = ".env"` (see [Secrets in .env](secrets.md)), mise sets the variable when you `cd`
   into the project, and sops finds it:

    ```bash
    SOPS_AGE_KEY=AGE-SECRET-KEY-1...
    ```

    `.env` **must** be in `.gitignore`. Check it with `git status --ignored`. Keep a copy of the
    private key in your password manager: if you lose it, the secrets are lost too.

    This key decrypts every secret in the repository. An AI agent that can read `.env` can
    read the key, too. Do not give agents the production key.

2. Commit a `.sops.yaml` with the public keys. It tells sops which files to encrypt for whom.
   Give every person and CI their own key, separated by commas:

    ```yaml
    creation_rules:
      - path_regex: secrets/.*\.yaml$
        age: age1...alice,age1...bob,age1...ci
    ```

3. Create or change a secret file. sops opens it decrypted in your editor and saves it
   encrypted:

    ```bash
    sops edit secrets/prod.yaml
    sops decrypt secrets/prod.yaml   # show it decrypted
    ```

4. Commit `secrets/prod.yaml`. It is encrypted, so this is fine.

When someone leaves, remove their public key from `.sops.yaml` and run
`sops updatekeys secrets/prod.yaml`. They may still have old copies, so change the secrets
themselves, too.

CI gets its private key as a CI secret (on GitHub: Settings, Secrets and variables, Actions).
The workflow must pass it on:

```yaml
    env:
      SOPS_AGE_KEY: ${{ secrets.SOPS_AGE_KEY }}
```

Flux can [decrypt sops files](https://fluxcd.io/flux/guides/mozilla-sops/) itself, with its own
key stored in the cluster. Ansible reads them with the
[community.sops](https://docs.ansible.com/projects/ansible/latest/collections/community/sops/)
collection.

See the [sops docs](https://getsops.io/docs/) for more, or ask your favorite AI tool.

