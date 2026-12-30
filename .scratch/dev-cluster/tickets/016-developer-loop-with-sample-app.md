# 016 — Developer loop with a sample app

**What to build:** A sample app goes through the full developer loop: build, push, pin the tag in kustomize, apply, and reach it over HTTP. This is the first check of the image workflow end to end.

**Blocked by:** [010](010-ingress-reachable-from-host.md), [011](011-host-registry-wired-to-cluster.md)

**Status:** ready-for-agent

- [ ] The sample app's kustomization includes its own Namespace, a Deployment, a Service, and an Ingress at `<app>.localhost`.
- [ ] The image is `localhost:5001/dev/<app>:<tag>`, using a unique tag per build.
- [ ] The commands `docker build`, `docker push`, `kustomize edit set image`, and `kubectl apply -k` run in order and succeed.
- [ ] `http://<app>.localhost/` returns 200.
- [ ] The commands that worked are recorded in [design.md](../../../design.md), replacing the unverified note.
