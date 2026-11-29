# Kubernetes

## Even on a single machine { #single-machine }

Do you run services in containers? Use Kubernetes, even if you have only one machine. It is
much better than Docker or Podman:

- **You describe the state, Kubernetes keeps it.** YAML files say what should run. That is
  exactly what [GitOps](gitops.md#gitops) needs: Flux or Argo CD apply them from the repository.
- **It heals itself.** A crashed container is restarted, a failed health check takes it out of
  traffic, an update rolls out without downtime.
- **One way for everything.** The same `kubectl`, the same manifests and Helm charts work on
  one machine and on a big cluster. Certificates, ingress and monitoring come as ready-made
  packages.

For a single machine, use [k3s](https://k3s.io/): one small binary, a complete Kubernetes,
ready for production. k3s runs on the server: see the
[k3s quick start](https://docs.k3s.io/quick-start).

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

## The goal: Kubernetes all the way { #cluster-api }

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
