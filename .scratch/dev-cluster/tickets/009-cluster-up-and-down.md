# 009 — Cluster up and down

**What to build:** `devkube up` creates the kind cluster `devkube` from the kind config, and `devkube down` deletes it. The CLI lives in `cmd/devkube`. This is the walking skeleton: no ingress or registry yet.

**Blocked by:** None — can start immediately.

**Status:** ready-for-agent

- [ ] Before the first run on this Mac, the prototype `devkube` cluster (created without the containerd `config_path` patch) is deleted.
- [ ] `devkube up` creates the cluster with port 80 mapped to `127.0.0.1` and the containerd `config_path` patch set.
- [ ] `kubectl get nodes` works with context `kind-devkube`.
- [ ] `devkube down` deletes the cluster and removes the `kind-devkube` context from kubeconfig.
