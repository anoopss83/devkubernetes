# 012 — Preflight checks

**What to build:** Before `devkube up` changes anything, it checks the host. A developer on an unsuitable host gets a clear message and no partial cluster.

**Blocked by:** [009](009-cluster-up-and-down.md)

**Status:** ready-for-agent

- [ ] `docker info` succeeds. Otherwise `up` stops and says the Docker runtime is not running.
- [ ] `kind`, `kubectl`, `kustomize`, and `helm` are on `PATH`. A missing tool stops `up` with a message naming it. `up` does not install anything.
- [ ] The host has at least 4 CPUs and 8 GB of memory. Below that, `up` stops with an error that gives the detected values.
- [ ] Host ports 80 and 5001 are free, or port 5001 is held by the devkube registry. A conflict stops `up` and names the port.
- [ ] Each failure case is tested, and a failed check leaves no cluster, registry, or Helm release behind.
