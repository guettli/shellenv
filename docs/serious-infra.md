# Serious infrastructure

## The goals

- **No Ansible, no Terraform.** Nobody configures servers. There is nothing to configure.
- **Not much fiddling at the [root level](mise.md#three-levels).** The operating system of a
  node is small and the same everywhere. You do not install packages on it, and you do not log in
  to change it ([look, don't touch](ssh.md#look-dont-touch)).
- **Linux servers are dumb nodes.** They are created and deleted, again and again. A node has
  no name you need to remember, and nothing on it that you need to keep.
- **[Cluster API](https://cluster-api.sigs.k8s.io/) creates, updates and deletes Kubernetes
  clusters.** A cluster and its nodes are YAML in git, like everything else. A provider for
  your hypervisor or for bare metal creates the machines. The nodes may be VMs or bare metal.
- **There is no workload outside Kubernetes.** No service runs "just on that one server".
- **Every node can be drained and deleted at any time**, without interrupting production.
  *Draining* moves all pods away from a node, so it can go down. Run more than one *replica*
  (copy) of every pod, and use
  [PodDisruptionBudgets](https://kubernetes.io/docs/tasks/run-application/configure-pdb/), so
  Kubernetes knows how many may be down at the same time.
- **No forced drain.** A drain waits until the PodDisruptionBudgets allow it. Never force it,
  and set no drain timeout in Cluster API. Example: while CloudNativePG copies the data to a
  second node, the drain must not interrupt that copy.
- **Servers are rebooted every week.** A tool does it, one node after the other, for example
  [kured](https://kured.dev/). Or Cluster API replaces the nodes with fresh ones. A node with an
  *uptime* (time since the last reboot) of more than 8 days means something is wrong.
- **No shared network storage between the nodes.** Cloud-native applications are *stateless*:
  a pod keeps no data of its own, so it can be deleted and started on another node. It needs
  no *persistent volume* (PV): a disk for a pod, requested with a PersistentVolumeClaim (PVC).
  The state lives in object storage (S3), databases, key-value stores (like Redis) and message
  brokers (like Kafka).
- **Stateful services use fast local storage.** Object storage, databases, key-value stores and
  message brokers keep their data on the local disks of their nodes. They replicate it on their
  own: the service copies its data to other nodes, for example PostgreSQL with
  [CloudNativePG](https://cloudnative-pg.io/). When a node goes away, the other copies still
  have the data.
- **No workload in VMs.** If a legacy workload really needs a VM, [KubeVirt](https://kubevirt.io/)
  runs it, managed by Kubernetes like a pod.
- **GitOps applies plain YAML.** [Flux](https://fluxcd.io/) or
  [Argo CD](https://argo-cd.readthedocs.io/) apply pre-rendered YAML files from git. They do
  not render Helm charts themselves. A Helm chart is a package of templates; *rendering* turns
  it into plain YAML. You render the charts in CI first, for example with
  [`helm template`](https://helm.sh/docs/helm/helm_template/), and commit the result: the
  [Rendered Manifests Pattern](https://akuity.io/blog/the-rendered-manifests-pattern). The
  pull request then shows exactly what changes in the cluster.
- **No service mesh.** A service mesh, like Istio, puts an extra proxy next to every pod for
  encryption and traffic control. You do not need it. Kubernetes networking with the network
  plugin [Cilium](https://cilium.io/) is enough.

## Why

Every goal removes a kind of work that does not scale: a server that is special, a change
nobody can repeat, an update that waits for a maintenance window. What is left is git, pull
requests and [CI](gitops.md#ci). Broken things are replaced, not repaired.

See the [Cluster API book](https://cluster-api.sigs.k8s.io/) for more, or ask your favorite AI
tool.
