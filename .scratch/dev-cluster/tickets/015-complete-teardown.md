# 015 — Complete teardown

**What to build:** `devkube down` removes the cluster and the registry with its images. Images in the host's Docker daemon are kept.

**Blocked by:** [011](011-host-registry-wired-to-cluster.md)

**Status:** done

- [x] `down` deletes the `devkube` cluster and removes `kind-registry` with its anonymous volume.
- [x] Host Docker images, including those tagged `localhost:5001/dev/*`, are kept.
- [x] After `down`, no `devkube` cluster, no `kind-registry` container, and no registry volume remain.
- [x] A second `devkube down` succeeds and changes nothing.
