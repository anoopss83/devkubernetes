# Harbor inside kind over plain HTTP

Ticket: [004](../tickets/004-research-harbor-on-kind.md). Map: [dev cluster](../map.md).
Tags: **[UNVERIFIED]** = not confirmed by a running test or a source I could read in full.

## Recommendation

Run the official Harbor chart in the kind cluster with one hostname, `kind-control-plane` (the default name for a kind cluster called `kind`), used everywhere:

- **Chart**: `harbor/harbor` 1.18.x (Harbor v2.14 per the chart's compatibility matrix). Pin the exact patch version with `helm search repo harbor/harbor --versions`.
- **Exposure**: `expose.type: ingress`, `expose.tls.enabled: false`, `externalURL: http://kind-control-plane:80`, ingress host `kind-control-plane`. Ingress controller is chosen separately; it must listen on port 80 of the control-plane node.
- **Host-only**: kind `extraPortMappings` binds host `127.0.0.1:80` to the control-plane node's port 80. Nothing else is exposed.
- **Nodes pull**: every node gets `/etc/containerd/certs.d/kind-control-plane:80/hosts.toml` (delivered with `extraMounts`) that points to `http://kind-control-plane:80`.
- **Host pushes**: `kind-control-plane:80` in `~/.docker/daemon.json` under `insecure-registries`, plus a host `/etc/hosts` entry mapping `kind-control-plane` to `127.0.0.1`.

Why one name: Harbor builds its token realm from `externalURL`, and clients fetch tokens from that URL. A name only the host resolves (`localhost`) would send nodes to their own loopback. Using `kind-control-plane` is resolvable from nodes through Docker's embedded DNS on the kind network, and from the host through `/etc/hosts`. **[UNVERIFIED]** that this resolves end to end on Docker Desktop for macOS (see risks).

## Chart settings

Source: [harbor-helm README](https://github.com/goharbor/harbor-helm), [values.yaml](https://raw.githubusercontent.com/goharbor/harbor-helm/master/values.yaml)

```yaml
expose:
  type: ingress
  tls:
    enabled: false
  ingress:
    className: "<class of the chosen ingress controller>"
    hosts:
      core: kind-control-plane
    annotations:
      ingress.kubernetes.io/ssl-redirect: "false"
      nginx.ingress.kubernetes.io/ssl-redirect: "false"
      ingress.kubernetes.io/proxy-body-size: "0"
      nginx.ingress.kubernetes.io/proxy-body-size: "0"
externalURL: http://kind-control-plane:80
harborAdminPassword: "<set per environment; do not commit>"
trivy:
  enabled: false
persistence:
  enabled: true
```

- The README says to delete the `ssl-redirect` annotations when TLS is off. The chart default sets them to `"true"`. Setting them to `"false"` is my choice, because Helm merges maps and an empty map would keep the defaults. **[UNVERIFIED]** that Helm behaves this way for this chart.
- `proxy-body-size: "0"` is kept so large layer pushes are not cut off by the ingress.
- `expose.ingress.className` exists in values.yaml (default `""`). **[UNVERIFIED]** that a blank class works with the controller I pick.
- `harborAdminPassword` defaults to `Harbor12345` in values.yaml. Override it.
- Footprint: `metrics.enabled` and `cache.enabled` default to false. `trivy.enabled` defaults to true and is turned off here to cut the footprint; that drops vulnerability scanning. Notary and chartmuseum are not in the chart's parameter table.
- Persistence: database and Redis always get PVCs. The registry PVC defaults to 5Gi. `persistence.resourcePolicy` defaults to `keep`, so `helm uninstall` should leave PVCs behind **[UNVERIFIED]**.
- Requirements: Kubernetes 1.20+, Helm v3.2+. Compatibility matrix: chart 1.18 = Harbor v2.14, tested on Kubernetes 1.32–1.34.

Install:

```sh
helm repo add harbor https://helm.goharbor.io
helm install harbor harbor/harbor --version <1.18.x> -n harbor --create-namespace -f harbor-values.yaml
```

## kind config

Source: [kind private registries](https://kind.sigs.k8s.io/docs/user/private-registries/), [kind local registry](https://kind.sigs.k8s.io/docs/user/local-registry/)

```yaml
kind: Cluster
apiVersion: kind.x-k8s.io/v1alpha4
nodes:
- role: control-plane
  extraPortMappings:
  - containerPort: 80
    hostPort: 80
    listenAddress: "127.0.0.1"
    protocol: TCP
  extraMounts:
  - hostPath: /ABSOLUTE/PATH/certs.d/kind-control-plane:80
    containerPath: /etc/containerd/certs.d/kind-control-plane:80
- role: worker
  extraMounts:
  - hostPath: /ABSOLUTE/PATH/certs.d/kind-control-plane:80
    containerPath: /etc/containerd/certs.d/kind-control-plane:80
```

`certs.d/kind-control-plane:80/hosts.toml`:

```toml
server = "http://kind-control-plane:80"

[host."http://kind-control-plane:80"]
  capabilities = ["pull", "resolve"]
```

- containerd reads hosts config from `/etc/containerd/certs.d/<host>`. The kind local registry page shows this layout. The `config_path` patch is unnecessary for kind v0.27.0+ per that page; the cluster version used must be checked **[UNVERIFIED for the version in use]**.
- A port-bearing host uses `host_port` as the directory name on Unix (`kind-control-plane:80`) per the containerd hosts docs. Image references must include `:80`, because Docker treats a bare host as HTTPS.
- `hosts.toml` changes need no containerd restart per the containerd docs. Mounts are set at cluster creation, so a new cluster is needed to change them.
- The `[host."http://..."]` form is allowed per containerd hosts docs.
- Destination policy: containerd allows plain HTTP to the registry's own IP class; the registry sits on a private kind network address. **[UNVERIFIED]**: partial read of the destination policy doc; the token realm check is inferred from that rule.
- Ingress controller: it must run on the control-plane node and bind container port 80 to that node's port 80 (`hostPort` or a NodePort on the mapped port). The exact pattern depends on the controller and is not verified here.

## Host setup

Sources: [Docker insecure registries](https://docs.docker.com/engine/security/insecure-registries/) (via the dockerd reference), [Docker Desktop settings](https://docs.docker.com/desktop/settings-and-maintenance/settings/), [dockerd reference](https://docs.docker.com/reference/cli/dockerd/)

1. `/etc/hosts` (sudo): `127.0.0.1 kind-control-plane`. **[UNVERIFIED]** on Docker Desktop, the daemon runs in a VM and must resolve this name too.
2. `~/.docker/daemon.json`:

   ```json
   { "insecure-registries": ["kind-control-plane:80"] }
   ```

   Docker Desktop on macOS reads this file (the Docker Desktop settings page lists `$HOME/.docker/daemon.json` as the Docker Engine config). Restart Docker Desktop after editing **[UNVERIFIED]** restart step.
3. Docker treats `127.0.0.0/8` registries as insecure automatically. The docs say not to rely on this, so the explicit entry above is kept.
4. `docker login kind-control-plane:80`, then `docker push kind-control-plane:80/<project>/<image>`.

## Risks and unverified items

- **[UNVERIFIED] Docker Desktop daemon name resolution**: pushes run through Docker Desktop's VM daemon. The `/etc/hosts` mapping may not reach it. Test first with `docker push` before building on this design.
- **[UNVERIFIED] Port 80 on macOS**: binding host port 80 through Docker Desktop may need the "Allow privileged port mapping" setting. The current settings doc says privileged ports are reachable through loopback when "Allow privileged port forwarding to external machines" is off, and that this option needs no password in 4.97+. Port 80 cannot be swapped for another host port because Harbor's token realm must match on nodes and host.
- **[UNVERIFIED] Node DNS for the container name**: nodes resolving `kind-control-plane` through Docker DNS is inferred from the kind local registry page, which uses a container name in `hosts.toml`.
- **[UNVERIFIED] Single-label ingress host**: `kind-control-plane` has no dots. Ingress controllers usually accept it, but this was not tested.
- **[UNVERIFIED] Token realm handling by containerd**: the design avoids depending on whether containerd applies `hosts.toml` to the token realm, by making the realm name the same as the registry name.
- **Persistence**: images live in node-container storage on the `standard` StorageClass that kind installs (per kind's storage action source). `kind delete cluster` removes them. Surviving teardown needs a host-path PV via `extraMounts`; not designed here, to keep the setup simple.
- **Version discrepancy**: the Harbor docs selector shows 2.16.0 as latest; the chart matrix maps chart 1.18 to Harbor v2.14. The chart pin (1.18.x) is used here; confirm before upgrading.
- Admin password, ingress class, and host paths are environment-specific placeholders.

## Sources

- Harbor Helm chart README: https://github.com/goharbor/harbor-helm
- Harbor Helm values: https://raw.githubusercontent.com/goharbor/harbor-helm/master/values.yaml
- Harbor HA docs (version selector): https://goharbor.io
- kind private registries: https://kind.sigs.k8s.io/docs/user/private-registries/
- kind local registry: https://kind.sigs.k8s.io/docs/user/local-registry/
- kind storage action (source): https://raw.githubusercontent.com/kubernetes-sigs/kind/main/pkg/cluster/internal/create/actions/installstorage/storage.go
- containerd hosts config: https://github.com/containerd/containerd/blob/main/docs/hosts.md
- containerd destination policy: https://raw.githubusercontent.com/containerd/containerd/main/docs/destination-policy.md
- Docker insecure registries: https://docs.docker.com/engine/security/insecure-registries/
- dockerd reference: https://docs.docker.com/reference/cli/dockerd/
- Docker daemon configuration: https://docs.docker.com/engine/daemon/
- Docker Desktop settings: https://docs.docker.com/desktop/settings-and-maintenance/settings/
