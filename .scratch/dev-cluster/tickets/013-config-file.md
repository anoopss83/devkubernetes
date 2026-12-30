# 013 — Config file

**What to build:** Team defaults live in `devkube.yaml` at the repo root. Flags override the file, and the file overrides the built-in defaults.

**Blocked by:** [009](009-cluster-up-and-down.md)

**Status:** done

- [x] `devkube.yaml` holds `registry.port`, `traefik.chartVersion`, and `kind.nodeImage`.
- [x] Flags `--registry-port`, `--traefik-chart-version`, and `--node-image` override the file.
- [x] Built-in defaults apply when neither the file nor a flag sets a value.
- [x] The HTTP port is not configurable. Port 80 is fixed.
- [x] The constants used by [010](010-ingress-reachable-from-host.md) and [011](011-host-registry-wired-to-cluster.md) are replaced by config values. Changing the chart version in the file changes Traefik on the next `up`.
