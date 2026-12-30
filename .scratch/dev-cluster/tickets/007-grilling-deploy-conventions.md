# Grilling: deploy conventions

Status: closed (decided; image push end-to-end still depends on ticket 006)
Labels: `wayfinder:grilling` (HITL)
Assignee: s537330
Blocked by: [003](003-research-ingress-host-access.md), [004](004-research-harbor-on-kind.md)
Map: [Dev cluster: wayfinder map](../map.md)

## Question

Decide how developers deploy with kubectl, kustomize, and helm. Settle the namespace model (per app or per developer), the ingress resource pattern that gives an app a host-only HTTP URL, and the image workflow: build, tag, push to Harbor, reference the image in manifests.

## Decisions (confirmed by the user)

1. **Namespace model:** one Kubernetes namespace per app, named after the app. Per-developer namespaces add nothing, since each dev host has its own cluster.
2. **Namespace creation:** the app's own kustomization includes its Namespace resource, so one `kubectl apply -k` creates the namespace and the app. The developer and the bootstrap do not create app namespaces.
3. **App URL:** the app's own Ingress declares `host: <app>.localhost` with pathType Prefix, routing to its Service on port 80. The Ingress sets `ingressClassName: traefik` explicitly. The bootstrap does not generate Ingresses.
4. **Manifest location:** each app's manifests live in its own source repo. This repo holds only the cluster setup.
5. **Deploy tool:** kustomize by default. Helm only where an app needs a chart. Helm for every app was rejected.
6. **Image references:** full Harbor names in manifests: `host.docker.internal/dev/<app>:<tag>`.
7. **Build and push:** documented `docker build` and `docker push` commands in the app repo. No bootstrap push script and no per-app Makefile.
8. **Tag scheme:** a unique tag per build, such as the git short SHA. The manifest's tag is updated on each deploy, so containerd never reuses a cached tag.
9. **Harbor project:** the bootstrap creates a `dev` project, and all dev images go there. Harbor's default `library` is not used.

**Dependency:** decisions 6 to 8 are unverified end to end. The Harbor push is blocked by Docker Desktop's proxy (see [ticket 006](006-prototype-bootstrap-skeleton.md)). Containerd pulls from Harbor are also untested.
