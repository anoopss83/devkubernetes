# 010 — Ingress reachable from the host

**What to build:** `devkube up` installs Traefik through Helm at the pinned chart version, using the prototype values, and runs the smoke check. A developer can reach an app at `http://<app>.localhost` with no port.

**Blocked by:** [009](009-cluster-up-and-down.md)

**Status:** ready-for-agent

- [ ] Traefik installs with chart 43.4.0. Its `web` entrypoint uses hostPort 80, `websecure` is disabled, and it is the default ingress class.
- [ ] The smoke check passes when `http://localhost:80/` returns Traefik's 404, and `up` fails with a message when the connection is refused.
- [ ] `http://localhost:80/` returns 404 from Traefik.
- [ ] A sample app with an Ingress at `sample.localhost` returns 200 from `http://sample.localhost/`. The sample manifest is applied for this check only.
