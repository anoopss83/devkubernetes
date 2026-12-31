# devkubernetes

A local Kubernetes cluster for development and testing, built on [kind](https://kind.sigs.k8s.io/). One idempotent command creates or reconciles the cluster, and one command removes it.

> **Status:** the bootstrap is implemented for macOS. See [requirements.md](requirements.md) and [design.md](design.md).

## What you get

- One kind cluster named `devkube`, with kubeconfig context `kind-devkube`.
- Traefik ingress, reachable on host port 80.
- A local image registry at `localhost:5001`, which the cluster pulls from.
- Apps at `http://<app>.localhost`. HTTP only, no port in the URL.

## Requirements

- **Hosts:** macOS (including Apple Silicon) with Docker Desktop is the only required target. Linux is not a required target. Windows and WSL2 are not supported.
- **Resources:** at least 4 CPUs and 8 GB of memory, and at least 10 GB of free disk (20 GB recommended). The measurements are in [requirements.md](requirements.md#measured-footprint).
- **Tools on `PATH`:** `docker`, `kind`, `kubectl`, `kustomize`, `helm`. `devkube up` checks for them and stops if one is missing. It does not install them.

## Usage

Commands:

```sh
devkube up     # create or reconcile the cluster, registry, and ingress
devkube down   # remove the cluster and the registry
```

Team defaults live in `config/devkube.yaml`. Flags override the file. The cluster templates in `config/` are compiled into the binary.

`devkube down` keeps images built on the host, so a rebuild after `up` does not need a new build.

## Deploying an app

Each app keeps its manifests in its own repo, with its own namespace and Ingress at `<app>.localhost`. [examples/sample-app](examples/sample-app/) is a working reference. Run these from the app's root, with the standalone `kustomize` binary:

```sh
TAG=$(git rev-parse --short HEAD)
docker build -t localhost:5001/dev/<app>:$TAG .
docker push localhost:5001/dev/<app>:$TAG
cd k8s && kustomize edit set image localhost:5001/dev/<app>=localhost:5001/dev/<app>:$TAG
kustomize build . | grep 'image:'
kubectl apply -k . --context kind-devkube
kubectl -n <app> rollout status deploy/<app> --context kind-devkube
```

Check the `kustomize build` output before you apply. The Deployment's image must be `localhost:5001/dev/<app>:$TAG`. `kustomize edit set image` only changes the `images:` entry whose name matches. Any other entry for this app in `kustomization.yaml` can rewrite the image to a tag that was never pushed. Remove such entries, then run the build again.

## Limits

- Access is from the host only, over HTTP. HTTPS, LAN access, and trusted certificates are out of scope.
- Harbor is not used. The registry is a plain `registry:3` container.

## Documentation

- [requirements.md](requirements.md): scope and must-haves.
- [design.md](design.md): architecture, `up` and `down` steps, and acceptance checks.
- [.scratch/dev-cluster/research/](.scratch/dev-cluster/research/): research notes behind the design decisions.

## Contributing

Repo conventions for agents and contributors are in [AGENTS.md](AGENTS.md) and [.agents/conventions/git.md](.agents/conventions/git.md). Work on a branch, not on `main`, and open a pull request.
