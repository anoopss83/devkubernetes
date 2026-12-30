# 017 — Linux verification

**What to build:** Run the bootstrap on Linux with rootful Docker Engine and confirm the acceptance checks from the design. This ticket runs on the developer's Linux machine, not on the Mac.

**Blocked by:** [014](014-idempotent-up.md), [015](015-complete-teardown.md)

**Status:** ready-for-agent

- [ ] On Linux, `devkube up` creates the cluster, registry, and Traefik. `http://localhost:80/` returns 404 from Traefik.
- [ ] `*.localhost` resolves to loopback on the Linux host. If it does not, the fix is recorded before the ticket closes.
- [ ] `devkube up` run twice on Linux makes no changes.
- [ ] Push, pull, and sample-app access work as in [016](016-developer-loop-with-sample-app.md).
- [ ] `devkube down` run twice succeeds on Linux, and nothing devkube-owned remains.
- [ ] Any Linux-only failures are recorded, and each gets its own ticket.
