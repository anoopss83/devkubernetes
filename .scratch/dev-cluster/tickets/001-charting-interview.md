# Charting interview: destination and scope

Status: closed
Labels: `wayfinder:grilling` (HITL)
Assignee: none
Blocked by: none
Map: [Dev cluster: wayfinder map](../map.md)

## Question

Settle the destination, host scope, and the main constraints before charting the frontier.

## Resolution

- Destination: refined `requirements.md` plus an implementation-ready design document. Implementation is out of scope.
- Hosts: macOS and Linux, including Apple Silicon. Windows and WSL2 are out of scope.
- Reachability: host only. Workloads are not exposed to the LAN.
- HTTPS: HTTP only for now. Trusted or self-signed HTTPS is deferred.
- Harbor: a must-have, running inside the cluster. This moves the nice-to-have "deploy OCI repository in the cluster" into the must-have set, so `requirements.md` needs revising.
- Deployment: kubectl, kustomize, and helm. No Tilt or Skaffold.
- Bootstrap: an idempotent script with teardown, as the single developer entry point.
