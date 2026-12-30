# Grilling: bootstrap layout and lifecycle

Status: closed
Labels: `wayfinder:grilling` (HITL)
Assignee: s537330
Blocked by: [002](002-research-container-runtime.md), [003](003-research-ingress-host-access.md), [004](004-research-harbor-on-kind.md)
Map: [Dev cluster: wayfinder map](../map.md)

## Question

Settle the bootstrap's shape: the entry point and language, config file location and overrides, and what re-running does when the cluster already exists. Also settle teardown semantics, cluster name, kubeconfig handling, and the host port conflict between research 002 (8080) and research 003 (80).

## Resolution

- **Host HTTP port:** 8080. Port 8443 is not mapped while HTTPS is deferred.
- **One URL for Harbor:** the ingress listens on 8080 inside the cluster too, so the host and the nodes share one URL, `kind-control-plane:8080`, and the Harbor externalURL matches both. This revises research 004's port 80 to 8080 and is unverified until the prototype. App URLs become `http://<app>.localhost:8080`.
- **Entry point:** a Go CLI. It compiles to one binary per platform and has no runtime for developers to install. Assumed subcommands: `up` and `down`.
- **Teardown:** wipes everything, including Harbor images. A re-bootstrap starts clean.
- **Re-run:** `up` is idempotent. If the cluster exists, it skips creation and reconciles the ingress and Harbor.
- **Cluster name and kubeconfig:** fixed name `devkube`, written to the default `~/.kube/config` as context `kind-devkube`.
- **Configuration:** a YAML config file in the repo holds team defaults. Command-line flags override the file, and the file overrides built-in defaults.
