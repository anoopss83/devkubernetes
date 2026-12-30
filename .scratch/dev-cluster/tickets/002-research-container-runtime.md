# Research: container runtime for kind on macOS and Linux

Status: closed
Labels: `wayfinder:research` (AFK)
Assignee: s537330
Blocked by: none
Map: [Dev cluster: wayfinder map](../map.md)
Findings: `research/002-container-runtime.md`

## Question

Which container runtime should the bootstrap assume on macOS (Apple Silicon and Intel) and on Linux, and what must a developer install first? Compare Docker Desktop, Colima, Podman (rootful and rootless), and Docker Engine on Linux. Cover kind support, port mapping to the host for HTTP ingress, resource footprint, and licensing constraints for developers.

## Resolution

- macOS default: Colima with the Docker runtime (`brew install colima docker kind kubectl`, then `colima start --cpus 4 --memory 8`). Free at any company size (MIT) and uses the standard `docker` CLI.
- Linux default: rootful Docker Engine (Apache-2.0, kind's primary provider, no VM).
- Use hostPort 8080/8443 instead of 80/443 by default; ticket 003 should confirm host access.
- Fallback on macOS: Docker Desktop, only for organisations under 250 employees and under $10M revenue.
- Unverified: Colima `extraPortMappings` in a real run, rootful Podman on macOS, and actual cluster RAM/CPU use. See the findings file.

Findings: [research/002-container-runtime.md](../research/002-container-runtime.md)
