# Boring infrastructure

Boring is the goal: infrastructure that does not need your attention.
[boring-infra](https://guettli.github.io/boring-infra/) is the sister site of shellenv. It
describes the target, step by step:

- **Git decides what runs.** The desired state is in a git repository. A merged pull request
  is the only way a change reaches production. Nobody changes a server by hand. This is called
  *GitOps*.
- **Kubernetes, even on a single machine.** Kubernetes keeps running what the YAML files
  describe: it restarts crashed containers and rolls out updates without downtime. k3s for one
  machine, RKE2 for real clusters.
- **Nodes are replaced, not repaired.** Servers are dumb nodes: created, rebooted every week,
  deleted. [Cluster API](https://cluster-api.sigs.k8s.io/) does that, from YAML in git.
  Nothing on the nodes needs to be kept.
- **Applications are stateless.** The state lives in databases and object storage. They copy
  their data to other nodes on their own.
- **Secrets are in git, encrypted.** [sops](https://getsops.io/) and
  [age](https://age-encryption.org/) encrypt them. The cluster decrypts them with its own key.

You do not need all of it on day one. A script for your next [post-it](ssh.md#look-dont-touch)
is a good first step. Each step removes some work by hand.

See [boring-infra](https://guettli.github.io/boring-infra/) for more, or ask your favorite AI tool.
