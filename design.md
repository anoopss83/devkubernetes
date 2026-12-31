# Design: developer kind cluster

Status: implemented for macOS. Requirements are in [requirements.md](requirements.md). Decisions are recorded in the research notes in `.scratch/dev-cluster/research/`. Behavior marked **Verified** was checked on the prototype machine (macOS, Apple Silicon, Docker Desktop 29.9.3, kind v0.31.0, node image Kubernetes v1.35.0, Helm 4.3.3). Behavior marked **Unverified** has not been checked.

## Overview

One kind cluster per host, named `devkube`. A developer runs `devkube up` to create or reconcile it and `devkube down` to remove everything. The cluster runs Traefik as the ingress controller, bound to host `127.0.0.1:80`. A `registry:3` container runs on the host, on `127.0.0.1:5001`, and is connected to the kind Docker network so the cluster pulls from it directly.

```
host (127.0.0.1)
 ├─ :80   ──► kind node devkube-control-plane ──► Traefik (hostPort 80) ──► app Services
 └─ :5001 ──► container kind-registry (registry:3)
                  ▲ on the "kind" Docker network
                  └── node containerd pulls localhost:5001/... via http://kind-registry:5000
```

Developers build images on the host with `docker build`, push them to `localhost:5001`, and reference them in manifests by the same name. Node containerd maps that name to the registry container, so one image name works on both sides.

## Supported hosts and runtime

- macOS (including Apple Silicon): Docker Desktop. This is the only required target. **Verified** on this Mac.
- Linux is not a required target and is not tested.
- Colima on macOS is not part of this design. It was skipped, not tested.
- Windows and WSL2 are out of scope.

The bootstrap requires the Docker runtime and the kind, kubectl, kustomize, and helm binaries on `PATH`. It does not install them.

## Components and pinned versions

| Component | Version | Notes |
| --- | --- | --- |
| kind | v0.31.0 | Verified. Binary on developer's `PATH`. |
| Node image | `kindest/node:v1.35.0` | Verified. Pin explicitly so the cluster doesn't drift with the kind release. |
| Traefik chart | 43.4.0 (app v3.8.3) | Verified. Installed with Helm. |
| Registry | `registry:3` | Verified on the host and inside the kind network. |

Pins live in the config file (see below), so teams can change them in one place.

## Ports and URLs

- Host port 80, bound to `127.0.0.1` only. Apps are at `http://<app>.localhost`, with no port in the URL. This revises the 8080 default from ticket 005. Traefik binds the node's port 80 through a hostPort, and kind maps the host port to the node. **Verified.**
- Host port 5001, bound to `127.0.0.1`, for the registry. **Verified.**
- Port 443 is not mapped. HTTPS is deferred.
- `*.localhost` resolves to loopback on macOS without `/etc/hosts` edits. **Verified on macOS.** Linux **unverified**: some resolvers don't resolve `*.localhost`.

`up` refuses to start if host port 80 or 5001 is already in use by something other than the devkube registry, and reports the conflict.

## CLI

A Go binary, `devkube`, with two subcommands. Source lives in `cmd/devkube`.

- `devkube up`: create or reconcile the cluster. Idempotent.
- `devkube down`: remove the cluster and the registry with its images. Host Docker images are kept. Idempotent.

Config is a YAML file in the repo, `config/devkube.yaml`, holding team defaults. The cluster templates in `config/` are embedded in the binary. Flags override the file, and the file overrides built-in defaults.

```yaml
registry:
  port: 5001
traefik:
  chartVersion: 43.4.0
kind:
  nodeImage: kindest/node:v1.35.0
```

Flags mirror the keys: `--registry-port`, `--traefik-chart-version`, `--node-image`. The HTTP port is fixed at 80 and is not configurable, because the `http://<app>.localhost` convention depends on it.

The cluster name is fixed at `devkube`. Kubeconfig is written to the default `~/.kube/config` as context `kind-devkube`. kind handles this when the cluster is created and removes it on delete.

## `devkube up`

Each step must succeed on a second run without changing anything.

1. **Preflight.**
   - `docker info` succeeds.
   - `kind`, `kubectl`, `kustomize`, and `helm` are on `PATH`. Missing tools stop the run with a message naming the tool.
   - Host CPUs are at least 4 and memory is at least 8 GB. Below that, stop with an error.
   - Host ports 80 and 5001 are free, or 5001 is held by the devkube registry.
2. **Cluster.**
   - If `kind get clusters` doesn't list `devkube`, create it from the kind config below.
   - If it exists, check that node containerd has `config_path` set (see the Unverified note below). If not, stop with a message to run `devkube down` and then `devkube up`.
3. **Registry.**
   - If container `kind-registry` doesn't exist, create it: `docker run -d --restart=always -p 127.0.0.1:5001:5000 --network bridge --name kind-registry registry:3`.
   - If it exists but is stopped, start it.
4. **Network.** Connect `kind-registry` to the `kind` network if it isn't already connected. Check first, because `docker network connect` fails on a second run. The `kind` network exists only after step 2.
5. **Node registry mapping.** On each node, write `/etc/containerd/certs.d/localhost:5001/hosts.toml`:
   ```toml
   [host."http://kind-registry:5000"]
     capabilities = ["pull", "resolve"]
   ```
   Overwrite on every run, so a changed registry port takes effect. **Verified:** containerd picked this up without a restart.
6. **Registry discovery.** Apply a `local-registry-hosting` ConfigMap in `kube-public`, as kind's local-registry guide describes. Tools use it to find the registry. **Unverified** in this setup.
7. **Ingress.** `helm upgrade --install traefik traefik/traefik --version <chartVersion> -f <traefik values> -n traefik --create-namespace`. Add the Traefik Helm repo first, idempotently. **Verified** with the prototype values: web on hostPort 80, websecure disabled, Traefik as default ingress class, container port 8000 (the chart uses 8080 for its own entrypoint).
8. **Smoke check.** Wait for the Traefik rollout. Then request `http://localhost:80/`. A 404 from Traefik means it is serving. A connection error means it isn't.

### kind config

```yaml
kind: Cluster
apiVersion: kind.x-k8s.io/v1alpha4
name: devkube
nodes:
  - role: control-plane
    image: kindest/node:v1.35.0
    extraPortMappings:
      - containerPort: 80
        hostPort: 80
        listenAddress: "127.0.0.1"
        protocol: TCP
containerdConfigPatches:
  - |-
    [plugins."io.containerd.grpc.v1.cri".registry]
      config_path = "/etc/containerd/certs.d"
```

`config_path` is set only at cluster creation. A cluster created without it must be recreated. **Verified:** the prototype `devkube` cluster was created before this change and does not have it, so it must be deleted before the first real `up`.

## `devkube down`

Teardown is the only other entry point and removes everything, so a re-run starts clean.

1. `kind delete cluster --name devkube`. This removes the nodes, the cluster's images, Traefik, and the kubeconfig context. No-op if absent.
2. `docker rm -fv kind-registry`. The `-v` removes the registry's anonymous volume, which holds the images pushed to it. No-op if absent.
3. Check that nothing devkube-owned remains: no `devkube` cluster, no `kind-registry` container. Images in the host's Docker daemon are not removed, so developers' builds survive teardown.

## Developer workflow

### Image names

Images use the form `localhost:5001/dev/<app>:<tag>`. This replaces the `host.docker.internal/dev/<app>:<tag>` form from ticket 007. That name required Harbor, and Docker Desktop's proxy blocked pushes to it.

### Tags

Each build gets a unique tag, such as the git short SHA. The manifest's tag is updated on every deploy, so containerd never reuses a cached tag.

### Build, push, deploy

Documented in each app's repo. No bootstrap push script and no per-app Makefile. The reference app is `examples/sample-app/`.

Run from the app's root, with the standalone `kustomize` binary. `kubectl`'s built-in kustomize has no `edit` subcommand.

```sh
TAG=$(git rev-parse --short HEAD)
docker build -t localhost:5001/dev/<app>:$TAG .
docker push localhost:5001/dev/<app>:$TAG
cd k8s && kustomize edit set image localhost:5001/dev/<app>=localhost:5001/dev/<app>:$TAG
kubectl apply -k .
```

**Verified** with `examples/sample-app` on the Mac with the `devkube` cluster. Each command exited 0. The rollout completed, the Deployment ran `localhost:5001/dev/sample:<tag>`, and `http://sample.localhost/` returned 200. The first request sent right after `apply` can return Traefik's `404 page not found` for a few seconds, until Traefik loads the new Ingress. Retry before treating it as a failure.

## App manifests

Each app lives in its own repo and deploys with kustomize. Helm is used only where an app needs a chart.

- The app's kustomization includes its own Namespace named after the app. The developer and the bootstrap do not create app namespaces.
- The app's own Ingress declares `host: <app>.localhost`, `pathType: Prefix`, `ingressClassName: traefik`, and routes to its Service on port 80. The bootstrap does not generate Ingresses.

Example, adapted from the prototype's sample app (the manifest there used `app.localhost`):

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: sample
  namespace: sample
spec:
  ingressClassName: traefik
  rules:
    - host: sample.localhost
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: sample
                port:
                  number: 80
```

## Test runs

Automated test runs use the same cluster as development. How tests deploy and isolate themselves is not designed yet.

## Failure modes

- **Port conflict on 80 or 5001.** `up` stops in preflight and names the process holding the port, if it can find it.
- **Docker runtime stopped.** Preflight fails. A Docker Desktop restart stops containers. `kind-registry` has `--restart=always`, so it comes back with the daemon. Whether the kind node comes back is **unverified**.
- **Cluster created before `config_path` was set.** `up` stops with the recreate message above.
- **Registry name used before `up`.** Pulls fail until the registry is connected and the node mapping exists. Run `up` first.
- **Host without 4 CPUs or 8 GB.** `up` stops.

## Acceptance checks for implementation

Checks 1 to 6 run on macOS with Docker Desktop. They must all pass.

1. Fresh machine, `devkube up`: cluster, registry, and Traefik all come up. `http://localhost:80/` returns 404 from Traefik.
2. `devkube up` a second time: no changes, no errors.
3. Build and push `localhost:5001/dev/<app>:<tag>`. A pod in the cluster pulls and runs it, and the registry log shows the node's GET.
4. Apply the sample app with an Ingress at `<app>.localhost`. `curl http://<app>.localhost/` returns 200.
5. `devkube down` followed by a second `devkube down`: no errors. No `devkube` cluster and no `kind-registry` container. Host images tagged `localhost:5001/dev/*` are still present.
6. `devkube up` after `down`: a clean rebuild with the same results as step 1.

## Unverified and open

- Linux: Docker Engine, `*.localhost` resolution, and the full `up`/`down` path.
- Colima on macOS: not tested.
- `local-registry-hosting` ConfigMap discovery: applied, not checked against a tool that uses it.
- Whether the kind node restarts after a Docker Desktop restart.

## Out of scope

- Harbor and any in-cluster registry. Dropped, see [requirements.md](requirements.md).
- Windows and WSL2.
- LAN access, HTTPS, trusted or self-signed certificates.
- Tilt, Skaffold, or any dev loop beyond kind, kubectl, kustomize, and helm.
- Implementation. This doc is the input for it.
