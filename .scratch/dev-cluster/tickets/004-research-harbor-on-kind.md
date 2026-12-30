# Research: Harbor inside kind, with plain-HTTP pulls

Status: closed
Labels: `wayfinder:research` (AFK)
Assignee: s537330
Blocked by: none
Map: [Dev cluster: wayfinder map](../map.md)
Findings: `research/004-harbor-on-kind.md`

## Question

How should Harbor run inside a kind cluster as the developer image registry? How do kind nodes pull from it, and how does the host push to it, over plain HTTP? Cover the official Helm chart, minimal footprint and persistence options, exposure through a host-only ingress, the containerd configuration kind needs to trust an HTTP registry, and the matching insecure-registry setting on the host runtime.

## Resolution

Run the `harbor/harbor` 1.18.x chart with `expose.type: ingress`, TLS off, and `externalURL: http://kind-control-plane:80`, using one name everywhere: kind `extraPortMappings` bind host `127.0.0.1:80`, each node's containerd `certs.d/kind-control-plane:80/hosts.toml` points to the in-cluster ingress, and the host uses `/etc/hosts` plus `insecure-registries` in `~/.docker/daemon.json`. Trivy off and PVCs on for a small footprint. Unverified: Docker Desktop daemon name resolution, binding host port 80 on macOS, and token realm handling. Findings: [research/004-harbor-on-kind.md](../research/004-harbor-on-kind.md)
