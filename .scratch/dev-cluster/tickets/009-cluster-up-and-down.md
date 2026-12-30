# 009 — Cluster up and down

**What to build:** `devkube up` creates the kind cluster `devkube` from the kind config, and `devkube down` deletes it. The CLI lives in `cmd/devkube`. This is the walking skeleton: no ingress or registry yet.

**Blocked by:** None — can start immediately.

**Status:** done

- [x] Before the first run on this Mac, the prototype `devkube` cluster (created without the containerd `config_path` patch) is deleted.
- [x] `devkube up` creates the cluster with port 80 mapped to `127.0.0.1` and the containerd `config_path` patch set.
- [x] `kubectl get nodes` works with context `kind-devkube`.
- [x] `devkube down` deletes the cluster and removes the `kind-devkube` context from kubeconfig.
