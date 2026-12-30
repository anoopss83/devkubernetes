# Prototype: bootstrap skeleton

Status: closed (Harbor dropped; the prototype's push result is the reason. Host registry tested instead, see research/host-registry-alternative.md)
Labels: `wayfinder:prototype` (HITL)
Assignee: s537330
Blocked by: [005](005-grilling-bootstrap-lifecycle.md)
Map: [Dev cluster: wayfinder map](../map.md)
Asset: `.scratch/dev-cluster/prototype/` (kind-config.yaml, traefik-values.yaml, harbor-values.yaml, sample-app.yaml)

## Question

Build a rough, throwaway skeleton that creates the kind cluster and ingress, deploys a sample app reachable at `http://<name>.localhost`, and pushes an image to Harbor. The point is to react to real behavior and surface wrong assumptions, not to produce the bootstrap.

## Findings

Verified on this Mac (Apple Silicon, Docker Desktop 29.9.3, kind v0.31.0, Kubernetes v1.35.0, Helm 4.3.3):

- **Traefik via hostPort works.** Chart 43.4.0 (app v3.8.3) on the control-plane, with `web` bound to hostPort. The container port stays on Traefik's default 8000, because the chart already uses 8080 for its own `traefik` entrypoint. `service.type` is rejected by the v43 schema and was removed.
- **`*.localhost` works on macOS** on port 80: `http://app.localhost/` returns 200.
- **The node name is `devkube-control-plane`**, not `kind-control-plane`. Research 004 assumed the default cluster name.
- **Harbor 1.18.6 (app 2.14.6) installs**, with all six pods running. Trivy is off and TLS is off. Chart 1.20.0 is the 2.16 release, which research 004 listed as latest. The jobservice restarted 3 times while the database came up. Normal startup churn, not a fault.
- **`devkube-control-plane` cannot be the Harbor name.** The Docker daemon can't resolve it, so host pushes fail. Host `/etc/hosts` edits need sudo. Research 004's route is refuted for Docker Desktop.
- **Port 8080 cannot be the Harbor port.** Harbor's advertised token realm dropped the port: `Bearer realm="http://devkube-control-plane/service/token"`, though `EXT_ENDPOINT` included `:8080`. Token requests would go to port 80.
- **Port 80 with `host.docker.internal` works, except the push.**
  - The realm is `http://host.docker.internal/service/token`, with no port. The daemon can reach it on port 80.
  - The node reaches Harbor's API at `http://host.docker.internal` (200).
  - `docker login` succeeds once `host.docker.internal` is in `insecure-registries`. Before that, it failed on HTTPS 443.
- **The Mac can't resolve `host.docker.internal`** (`dscacheutil` returns nothing). The daemon pushes, so the host CLI doesn't need it. Host-side tools like `crane` would need a workaround.

Not yet verified: a successful push and a containerd pull from Harbor. The push needs `insecure-registries` in the Docker Desktop engine config, which takes a Docker Desktop restart. The containerd pull needs `config_path` and a `hosts.toml` in the kind config.

## Done since the port-80 switch

- Added `host.docker.internal` to `insecure-registries` in `~/.docker/daemon.json` (backup in the session temp directory). Restarted Docker Desktop with your approval. All seven containers that were running before the restart (dev-postgres, dev-mosquitto, deploy-limiterd, deploy-limiterd2–4, deploy-postgres) are running again.
- `docker login host.docker.internal` succeeds over plain HTTP.
- Harbor's upload endpoint answers 202 with a plain `http://` Location.
- **Push still fails.** The daemon sends the blob HEAD to `https://host.docker.internal/...`. Its log shows a CONNECT to `host.docker.internal:443` through Docker Desktop's internal HTTP proxy, `http.docker.internal:3128`. Docker Desktop is in "system" proxy mode. The Mac has no system proxy, so the setting comes from Docker Desktop's own VM config. Excluding `host.docker.internal` needs a change in Docker Desktop's proxy settings, which I didn't make.

## Decision needed

Pick how to get the daemon's blob requests off the proxy:

1. Add `host.docker.internal` to Docker Desktop's proxy "No Proxy" list (Settings → Resources → Proxies, or the equivalent engine config). This is a settings change and probably needs another restart, which stops the developer containers again.
2. Accept that Docker Desktop's proxy breaks this path, and record it as a constraint. Use Colima for macOS as ticket 002 recommended, if its VM doesn't inject the same proxy. This is unverified.
3. Stop the push test here, and test the containerd pull and the rest of the design later.

Containerd pulls from Harbor have not been tested. They need a `config_path` and `hosts.toml` in the kind config.

## Outcome

Harbor was dropped by the user, so the open decision above is moot. The host push path that Docker Desktop's proxy blocked was the reason. Pushes to a host registry on `localhost` work with Docker Desktop's default settings. Node pulls from that registry were verified in research/host-registry-alternative.md.

## Changed decisions from ticket 005

- Host port: **80** (was 8080). The realm-port problem makes 8080 unusable for Harbor.
- Harbor name: **`host.docker.internal`** (was `devkube-control-plane` via `/etc/hosts`). Ticket 005's "one URL" rule still holds, but the URL is now `http://host.docker.internal`.
- App URLs: **`http://<app>.localhost`** with no port.
