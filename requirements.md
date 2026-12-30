# Goal

Developers need a Kubernetes cluster for development and testing on their dev host. Setup must be simple.

## Proposed tech stack

- Kubernetes cluster on kind
- Standard tooling only: kind, kubectl, kustomize, helm
- Traefik as the ingress controller, installed with Helm and exposed on host port 80
- A plain OCI registry (`registry:3`) on the host, connected to the cluster the way kind's local-registry guide describes
- Docker Desktop on macOS and Docker Engine on Linux. Colima is not verified yet.

## Supported hosts

- macOS, including Apple Silicon
- Linux
- Not Windows or WSL2

## Must have

- Developers run one idempotent bootstrap on their host that creates or reconciles the cluster. Teardown is the only other entry point.
- One cluster per host. Its ingress binds host port 80, so a second running cluster cannot coexist with it.
- The Docker runtime has at least 4 CPUs and 8 GB of memory.
- The bootstrap checks for the Docker runtime, kind, kubectl, kustomize, and helm, and stops with a clear message if any is missing. It does not install them.
- The bootstrap checks host CPUs and memory against the minimum and stops with an error if the host is below it.
- Teardown removes the cluster, its ingress, and the local registry with its images. Images in the host's Docker daemon are kept.
- Developers deploy their apps and Kubernetes artifacts with kubectl, kustomize, and helm only.
- Each app runs in its own Kubernetes namespace, which the app's own kustomization creates.
- Each app is reachable from the host over HTTP at `http://<app>.localhost`, with no port.
- Developers build and push app images to the local registry and reference them in manifests by their full name, with a unique tag per build.
- Access is from the host only, over HTTP only.
- Automated test runs use the same cluster as development.

## Nice to have

- None recorded yet.

## Open questions

- Recommended free disk space for images and volumes. Not measured yet; the figure must come from a cluster without Harbor.
- Whether Colima can replace Docker Desktop on macOS without the proxy issue that Docker Desktop has. Not tested; Docker Desktop is the only macOS runtime for now.

## Definition of done

- Refine requirements so that it is well understood by the agent
- Create a design document which can be used for implementation.

## Out of scope

- Implementation is out of scope currently. It can change later, after design is complete.
- Windows and WSL2.
- Access from other machines on the LAN.
- HTTPS, and trusted or self-signed certificates.
- Tilt, Skaffold, or other dev-loop tools.
- Harbor or any in-cluster image registry. Harbor was dropped because the host push path was blocked by Docker Desktop's proxy, and its token realm needs port 80. Do not reintroduce it without revisiting these decisions.
