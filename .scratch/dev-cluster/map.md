# Dev cluster: wayfinder map

Label: `wayfinder:map`

## Destination

Refined `requirements.md` and an implementation-ready design document for a developer Kubernetes cluster on kind. Developers run one idempotent bootstrap on macOS or Linux to create the cluster with ingress and a host registry (`registry:3`). They deploy apps with kubectl, kustomize, and helm, and reach them over HTTP from the host. Output: [requirements.md](../../requirements.md) and [design.md](../../design.md).

## Notes

- Domain: local developer Kubernetes environment. One kind cluster per dev host, named `devkube`. Use the terms cluster, bootstrap, registry, and ingress consistently.
- Skills: `/grilling` and `/domain-modeling` for grilling tickets. `/research` for research tickets.
- Standing preferences: simplest setup that works. Standard tooling only (kind, kubectl, kustomize, helm). No Windows or WSL2. Host-only HTTP.
- Tracker: local markdown in `.scratch/dev-cluster/`. The repo has no tracker doc, so this is the default. Blocking is a `Blocked by` line in each ticket.
- The repo is not git, so research findings are files in `research/`, not branches.

## Decisions so far

- [Charting interview: destination and scope](tickets/001-charting-interview.md): destination is refined requirements plus a design doc. Hosts are macOS and Linux. Access is host-only over HTTP. Bootstrap is an idempotent script with teardown.
  - **Superseded:** "Harbor runs in the cluster." Harbor was dropped. See below.
- [Research: container runtime for kind](tickets/002-research-container-runtime.md): Colima with Docker on macOS, rootful Docker Engine on Linux. Docker Desktop is the fallback only for small organisations. Unverified: Colima port mappings and real RAM and CPU use.
  - **Superseded:** the host ports 8080 and 8443. Ticket 005 and the prototype set host port 80 and registry port 5001. Port 443 is not mapped.
  - **Changed:** the prototype machine runs Docker Desktop, not Colima. Colima was skipped for now, so Docker Desktop is the only macOS runtime in the requirements.
- [Research: ingress and host-only HTTP access](tickets/003-research-ingress-host-access.md): Traefik via Helm, exposed through a kind port mapping to 127.0.0.1:80, with HTTP-to-HTTPS redirect off. Use `*.localhost` hostnames, which resolve on macOS without edits. Linux `*.localhost` is unverified.
- [Research: Harbor inside kind, with plain-HTTP pulls](tickets/004-research-harbor-on-kind.md): **Superseded.** Harbor was dropped. The prototype showed Docker Desktop's proxy blocks pushes to `host.docker.internal`, and the token realm needs port 80. See [host registry research](research/host-registry-alternative.md).
- [Bootstrap layout and lifecycle](tickets/005-grilling-bootstrap-lifecycle.md): Go CLI with `up` and `down`. Teardown wipes everything. `up` is idempotent. Cluster is `devkube` in the default kubeconfig as `kind-devkube`. YAML config in the repo, overridden by flags.
  - **Revised by the prototype:** host HTTP port is 80, not 8080, since the Harbor token realm dropped the port. Harbor was dropped later, so the port is no longer tied to Harbor.
  - **Superseded:** Harbor teardown and Harbor name resolution. The registry is `registry:3`, wired as in kind's local-registry guide. See [host registry research](research/host-registry-alternative.md).
- [Grilling: deploy conventions](tickets/007-grilling-deploy-conventions.md): one namespace per app, created by the app's own kustomization. Each app's Ingress declares `<app>.localhost` with `ingressClassName: traefik`. Manifests live in each app's repo, deployed with kustomize, and helm where needed. Unique tag per build. Each app's `kubectl apply -k` creates its namespace.
  - **Superseded:** image names `host.docker.internal/dev/<app>:<tag>` and the Harbor `dev` project. Images are now `localhost:5001/dev/<app>:<tag>`.
- [Requirements revised](tickets/008-grilling-refine-requirements.md): host registry instead of Harbor. Requirements also record one cluster per host, a minimum of 4 CPUs and 8 GB, required and checked prerequisites, and test runs sharing the dev cluster. See [requirements.md](../../requirements.md).
- Design decisions confirmed by the user: teardown keeps images in the host's Docker daemon, `up` stops with a recreate message instead of recreating a cluster without `config_path`, the CLI is named `devkube`, and the registry port is configurable while the HTTP port is fixed at 80.
- Implementation tickets: [009](tickets/009-cluster-up-and-down.md) to [018](tickets/018-measure-footprint.md), split from the design. Ticket 017 runs on the user's Linux machine. The CLI source lives in `cmd/devkube`.
- [Design document](../../design.md): draft for implementation. Covers the bootstrap steps, config, teardown, the image and deploy workflow, acceptance checks, and what is still unverified.

## Not yet specified

- Recommended free disk space for images and volumes. Needs a measurement without Harbor.
- Colima as a macOS runtime. Skipped for now.
- Linux: Docker Engine, `*.localhost` resolution, and the full `up`/`down` path. Unverified.
- How automated test runs are isolated within the shared cluster.

## Out of scope

- Implementing the bootstrap or any cluster component. Implementation is deferred until the design is complete. See [charting interview](tickets/001-charting-interview.md).
- Windows and WSL2 hosts. See [charting interview](tickets/001-charting-interview.md).
- Reachability from other machines on the LAN. See [charting interview](tickets/001-charting-interview.md).
- Trusted or self-signed HTTPS for locally deployed apps. HTTP only for now. See [charting interview](tickets/001-charting-interview.md).
- Tilt or Skaffold dev loop. Standard CLIs only. See [charting interview](tickets/001-charting-interview.md).
- Harbor and any in-cluster image registry. See [requirements.md](../../requirements.md).
