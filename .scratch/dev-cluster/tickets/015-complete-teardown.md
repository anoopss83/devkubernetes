# 015 — Complete teardown

**What to build:** `devkube down` removes the cluster and the registry with its images. Images in the host's Docker daemon are kept.

**Blocked by:** [011](011-host-registry-wired-to-cluster.md)

**Status:** ready-for-agent

- [ ] `down` deletes the `devkube` cluster and removes `kind-registry` with its anonymous volume.
- [ ] Host Docker images, including those tagged `localhost:5001/dev/*`, are kept.
- [ ] After `down`, no `devkube` cluster, no `kind-registry` container, and no registry volume remain.
- [ ] A second `devkube down` succeeds and changes nothing.
