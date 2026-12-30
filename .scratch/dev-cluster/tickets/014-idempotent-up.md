# 014 — Idempotent up

**What to build:** Running `devkube up` again reconciles the environment and changes nothing that is already correct. A cluster from before the containerd patch is detected and not silently reused.

**Blocked by:** [010](010-ingress-reachable-from-host.md), [011](011-host-registry-wired-to-cluster.md), [012](012-preflight-checks.md), [013](013-config-file.md)

**Status:** ready-for-agent

- [ ] A second `devkube up` on a healthy environment makes no changes and exits 0.
- [ ] An existing cluster without the `config_path` patch makes `up` stop with a message to run `devkube down` and then `devkube up`. `up` does not delete the cluster.
- [ ] A stopped `kind-registry` is started again on `up`.
- [ ] The `kind` network connection is checked before connecting, so a second run does not fail.
- [ ] The Traefik release is reconciled with `helm upgrade --install`, and a second run is a no-op.
