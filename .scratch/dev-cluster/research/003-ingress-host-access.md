# Ingress and host-only HTTP access for kind

Ticket: [003](../tickets/003-research-ingress-host-access.md) · Map: [dev cluster](../map.md)
Date: 2026-12-28

Scope: host-only plain HTTP into a kind cluster on macOS and Linux. HTTPS and LAN reachability are out of scope.

## Recommendation

- **Controller: Traefik, installed with Helm**, exposed through a kind `NodePort` mapped to host `127.0.0.1:80`.
- **Hostnames: `*.localhost`.** No hosts-file edits and no dnsmasq on macOS (verified). Linux needs a check (see below); fall back to `/etc/hosts` entries before reaching for dnsmasq.
- **Not ingress-nginx.** It is retired (no releases or security fixes after March 2026).
- **Contour is the runner-up.** It is a fine choice with a plain-YAML install, but it runs more pods (Contour plus Envoy) for the same job.

Why Traefik: one Helm release and one Deployment for the basic setup. Its own quick start uses `*.localhost` hostnames, which matches the hostname approach above. The main cost is turning off its default HTTP-to-HTTPS redirect for an HTTP-only setup.

## Findings

### 1. ingress-nginx: excluded

- Retirement announced 2025-11-11. Maintenance halted March 2026; no further releases or security fixes. Follow-up statement 2026-01-29.
  - https://kubernetes.io/blog/2025/11/11/ingress-nginx-retirement/
  - https://kubernetes.io/blog/2026/01/29/ingress-nginx-statement/
- Its install guide still documents a local `localdev.me` example, but the project is retired, so the guide is not a basis for a new default.
  - https://kubernetes.github.io/ingress-nginx/deploy/

### 2. kind port mapping (applies to all controllers)

- `extraPortMappings` with `containerPort: 80`, `hostPort: 80`, `listenAddress: "127.0.0.1"` is the cross-platform way to reach the cluster from the host. The kind docs say to use it on Docker Desktop (macOS, Windows, Linux).
  - https://kind.sigs.k8s.io/docs/user/configuration/
- kind's ingress guide covers Ingress on kind. Its ingress IP is a Docker-network address (for example 172.18.x.x), which is not reliably reachable from the macOS host. Use `extraPortMappings` for host access rather than the node IP.
  - https://kind.sigs.k8s.io/docs/user/ingress/
- LoadBalancer is not provided by default. `cloud-provider-kind` (`go install sigs.k8s.io/cloud-provider-kind@latest`) gives kind a LoadBalancer. It is a separate long-running host process that needs privileges to bind ports, so it is an extra moving part. Not used in the recommendation.
  - https://kind.sigs.k8s.io/docs/user/loadbalancer/
  - https://kind.sigs.k8s.io/docs/user/ingress/

### 3. Traefik on kind

- The Traefik Kubernetes quick start uses k3d, not kind. It maps host ports 80/443 to the load balancer and disables the bundled Traefik.
  - https://doc.traefik.io/traefik/getting-started/kubernetes/
- The Traefik setup guide's Helm values set `ports.web.nodePort` (30000) and `ports.websecure.nodePort` (30001). It also adds a `web` to `websecure` HTTPS redirect. For HTTP-only, **drop the redirect block**.
  - https://doc.traefik.io/traefik/setup/kubernetes/
- For kind, the community pattern is a NodePort Service plus `extraPortMappings` from `containerPort: <nodePort>` to `hostPort: 80`. Sources are a community issue and a third-party write-up. Not verified against a live kind cluster here.
  - https://github.com/traefik/traefik-helm-chart/issues/388
  - https://blue42.net/devops/2021/k8s-kind-traefik/
- Install footprint: one Helm release (`traefik/traefik`), CRDs (IngressRoute, Middleware), and standard `Ingress` plus Gateway API support.

### 4. Contour on kind

- Install options: a single `kubectl apply -f https://projectcontour.io/quickstart/contour.yaml`, a Helm chart, or the Gateway provisioner.
  - https://projectcontour.io/getting-started/
- Footprint: 2 Contour pods plus 1 or more Envoy pods (Deployment), plus Services.
  - https://projectcontour.io/getting-started/
- Its getting-started guide expects a kind cluster "with port mappings configured" but uses `kubectl port-forward` for the demo. Making Envoy reachable on host port 80 needs a NodePort Service plus `extraPortMappings`, the same pattern as Traefik. Not verified here.
  - https://projectcontour.io/getting-started/

### 5. Hostname resolution

**macOS (verified on this machine, macOS 26.7.5, 2026-12-28):**
- `dscacheutil -q host` and Python `getaddrinfo` resolve `foo.localhost` to `127.0.0.1` and `::1`. `app.localtest.me` resolves to `127.0.0.1`. No hosts-file edits.
- `curl` against a local listener bound to `127.0.0.1:8099` returned 200 for `http://foo.localhost:8099/`, `http://app.localtest.me:8099/`, and the trailing-dot form `http://foo.localhost.:8099/`.
- Public DNS (1.1.1.1 and 8.8.8.8) returns `127.0.0.1` for `app.localtest.me` and `x.y.localtest.me`.
- No dnsmasq needed for `*.localhost` or `*.localtest.me`.

**Standards and docs:**
- RFC 6761 section 6.3: name resolution APIs SHOULD return the loopback address for `localhost` names, and resolver behavior is defined by protocol. This is a SHOULD, so implementations vary.
  - https://www.rfc-editor.org/rfc/rfc6761.html
- `localtest.me` and all `*.localtest.me` names point to `127.0.0.1` by public wildcard DNS. This needs internet DNS, and some networks filter it (DNS rebinding protection).
  - https://github.com/localtest-dot-me/localtest-dot-me.github.com/blob/master/README.md
  - The readme was fetched in this check; public resolution was confirmed with `dig` above.

**Linux (not verified on a Linux host):**
- nss-myhostname resolves `localhost` and any `*.localhost` name to `127.0.0.1` and `::1`. It needs `myhostname` in `/etc/nsswitch.conf` `hosts:` line. The man page recommends placing it after `files` and before `dns`.
  - https://man7.org/linux/man-pages/man8/nss-myhostname.8.html
- nss-resolve and systemd-resolved also resolve `localhost` subdomains. Enabled on systemd distributions with the `resolve` nss module.
  - https://www.mankier.com/8/nss-resolve
- Plain glibc without those modules is not guaranteed to resolve `*.localhost`. **Unverified:** distro defaults differ and need a check on the target Linux machine.

**Browser versus CLI:** browsers may resolve `*.localhost` internally, so a browser can work when `curl` or `ping` does not. Use `curl` to check, not the browser. Source: community posts (reddit TIL). Unverified against current browsers.

### 6. dnsmasq

Only needed for custom domains (for example `*.dev.test`) or offline use. Not needed for `*.localhost` on macOS. For Linux, start with `/etc/hosts` entries before adding a dnsmasq service.

## Decision inputs

| Criterion | Traefik | Contour | ingress-nginx |
|---|---|---|---|
| Maintained | Yes | Yes | Retired (March 2026) |
| kind host port 80 | NodePort plus `extraPortMappings`; drop HTTPS redirect | NodePort plus `extraPortMappings` | Documented, but retired |
| Install | One Helm release | One YAML or Helm | n/a |
| Pods for basic setup | 1 Deployment | 2 Contour plus 1+ Envoy | n/a |
| Matches "standard tooling" (kubectl, helm) | Helm (listed) | kubectl only | n/a |
| Hostname default | `*.localhost` (Traefik docs use it) | `local.projectcontour.io` (public DNS) | `localdev.me` example |

## Unverified (needs a check)

- Live kind test of the Traefik NodePort plus `extraPortMappings` path, on macOS and Linux.
- Exact Helm value names for the Traefik NodePort service type and the HTTP redirect removal. Confirm against the chart's `values.yaml` before use.
- Linux `*.localhost` resolution on the target distro (nsswitch `myhostname` or systemd-resolved).
- Whether browsers resolve `*.localhost` independently of the OS resolver in current versions.
- Offline behavior of `*.localhost` on macOS (the test above was online).

## Sources

- https://kind.sigs.k8s.io/docs/user/ingress/
- https://kind.sigs.k8s.io/docs/user/loadbalancer/
- https://kind.sigs.k8s.io/docs/user/configuration/
- https://kubernetes.github.io/ingress-nginx/deploy/
- https://kubernetes.io/blog/2025/11/11/ingress-nginx-retirement/
- https://kubernetes.io/blog/2026/01/29/ingress-nginx-statement/
- https://doc.traefik.io/traefik/getting-started/kubernetes/
- https://doc.traefik.io/traefik/setup/kubernetes/
- https://github.com/traefik/traefik-helm-chart/issues/388
- https://blue42.net/devops/2021/k8s-kind-traefik/
- https://projectcontour.io/getting-started/
- https://www.rfc-editor.org/rfc/rfc6761.html
- https://man7.org/linux/man-pages/man8/nss-myhostname.8.html
- https://www.mankier.com/8/nss-resolve
- https://github.com/localtest-dot-me/localtest-dot-me.github.com/blob/master/README.md
