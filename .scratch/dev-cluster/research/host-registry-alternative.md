# Research: plain registry on the host instead of Harbor in the cluster

Status: tested on this Mac (Docker Desktop 29.9.3, kind v0.31.0, node image Kubernetes v1.35.0). Not part of the Harbor decision yet. This only checks whether a host-side registry avoids the Docker Desktop proxy problem.

## What was tested

A `registry:2` container on the host, published on `localhost:5001`. A separate kind cluster, `registry-test`, with no port mappings, so `devkube` was not touched.

## Results

1. **Host push works without any Docker config change.** `docker push localhost:5001/dev/prototype-test:1` succeeded. Docker treats `127.0.0.0/8` as an insecure registry by default, so no `daemon.json` entry was needed. The push did not go through the `host.docker.internal` path that Docker Desktop's proxy blocks.
2. **Node pull works with a containerd mapping.** The node's containerd needed `config_path = "/etc/containerd/certs.d"` in a `containerdConfigPatches` block in the kind config. The node image did not set it by default. With that set, a `hosts.toml` under `certs.d/localhost:5001` pointed at `http://host.docker.internal:5001` served the pull. The registry logged 13 new GETs from the node's containerd after the image was removed and pulled again.

## Caveats

- `crictl pull` printed "Image is up to date" after the image had been removed, and the image was pulled from the registry anyway. Check the registry's request log, not the `crictl` message.
- Adding `config_path` to `devkube` needs the cluster recreated, because containerd config is read at node creation. This affects any bootstrap that adopts this option.
- The name in manifests stays `localhost:5001/dev/<app>:<tag>` for host push and node pull, so ticket 007's image decisions still hold, with the registry port changed from `host.docker.internal` to `localhost:5001`. Tickets 005 and 007 would need that change.
- Not tested: Harbor as a host Docker Compose stack, Linux hosts, and pushes of large images over this path.

## Kind's documented local registry (kind-network variant)

Tested in a separate cluster, `registry-kind-test`, following kind's local-registry guide. The registry is `registry:3`, named `kind-registry`, published on `127.0.0.1:5001`, and connected to the `kind` network. Each node's `hosts.toml` points to `http://kind-registry:5000`.

- **Host push:** `docker push localhost:5001/dev/prototype-test:1` succeeded with Docker Desktop's default settings. No Colima or proxy change.
- **Pod pull:** a pod running `localhost:5001/dev/prototype-test:1` reached Running. The kubelet's pull event reported success, and the registry logged the node's GET on the kind network, from a node address on that network.
- **Pull path:** this avoids `host.docker.internal` entirely, so node pulls no longer depend on the Docker Desktop VM gateway.

Not tested: the ConfigMap `local-registry-hosting` discovery, Linux hosts, and Colima.

## Cleanup

The test clusters, the registry container, and the local test tags were removed. `devkube` and the developer containers were left running.
