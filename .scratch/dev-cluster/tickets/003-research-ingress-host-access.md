# Research: ingress and host-only HTTP access for kind

Status: closed
Labels: `wayfinder:research` (AFK)
Assignee: s537330
Blocked by: none
Map: [Dev cluster: wayfinder map](../map.md)
Findings: `research/003-ingress-host-access.md`

## Question

Which ingress controller fits kind on macOS and Linux for host-only HTTP access, and how should hostnames resolve to the host? Compare ingress-nginx, Traefik, and Contour on kind port mapping and install footprint. Establish whether hostnames such as `*.localhost` or `*.localtest.me` work without hosts-file edits, or whether dnsmasq or similar is needed.

## Resolution

- Use Traefik (Helm) as the default controller. Expose it via a kind NodePort mapped to `127.0.0.1:80` with `extraPortMappings`. Turn off the default HTTP-to-HTTPS redirect.
- Use `*.localhost` hostnames. On macOS they resolve without hosts-file edits or dnsmasq (verified). Linux is unverified; fall back to `/etc/hosts` before dnsmasq.
- ingress-nginx is retired (March 2026), so it is excluded. Contour is the runner-up.
- Unverified: live kind test of the Traefik NodePort path, Helm value names, and Linux `*.localhost` behavior.

Findings: [research/003-ingress-host-access.md](research/003-ingress-host-access.md)
