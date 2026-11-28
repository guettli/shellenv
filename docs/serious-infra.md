# Serious infrastructure

The pages before show how to start: scripts, Ansible, k3s on one machine. This page shows where
you go. It is how infrastructure runs when it is done seriously.

## The rules

- **No Ansible, no Terraform.** Nobody configures servers. There is nothing to configure.
- **Not much fiddling at the root level.** The operating system of a node is small and the same
  everywhere. You do not install packages on it, and you do not log in to change it.
- **Linux servers are dumb nodes.** They are created and deleted, again and again. A node has
  no name you need to remember, and nothing on it that you need to keep.
- **[Cluster API](https://cluster-api.sigs.k8s.io/) creates, updates and deletes Kubernetes
  clusters.** A cluster and its nodes are YAML in git, like everything else.
- **There is no workload outside Kubernetes.** No service runs "just on that one server".
- **Every node can be drained and deleted at any time**, without interrupting production. Run
  more than one replica, and use
  [PodDisruptionBudgets](https://kubernetes.io/docs/tasks/run-application/configure-pdb/), so
  Kubernetes knows how many may be down at the same time.
- **Servers are rebooted every week.** A node with an uptime of more than 8 days means
  something is wrong.
- **Stateful workload uses local storage** and does the replication at the application level:
  the database replicates itself, for example PostgreSQL with
  [CloudNativePG](https://cloudnative-pg.io/). No shared network storage between the nodes.
- **No VMs.** If a legacy workload really needs a VM, [KubeVirt](https://kubevirt.io/) runs it,
  managed by Kubernetes like a pod.
- **GitOps applies plain YAML.** [Flux](https://fluxcd.io/) or
  [Argo CD](https://argo-cd.readthedocs.io/) apply pre-rendered YAML files from git. They do
  not render Helm charts themselves. You render the charts before, in CI, and commit the result:
  the [Rendered Manifests Pattern](https://akuity.io/blog/the-rendered-manifests-pattern). The
  pull request then shows exactly what changes in the cluster.
- **No service mesh.** You do not need Istio or similar. Kubernetes networking (with
  [Cilium](https://cilium.io/)) is enough.

## Why

Every rule removes a kind of work that does not scale: a server that is special, a change
nobody can repeat, an update that waits for a maintenance window. What is left is git, pull
requests and [CI](checks.md#ci). Everything else is replaced, not repaired.

See the [Cluster API book](https://cluster-api.sigs.k8s.io/) for more, or ask your favorite AI
tool.
