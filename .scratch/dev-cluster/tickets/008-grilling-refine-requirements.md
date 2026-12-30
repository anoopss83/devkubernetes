# Grilling: refine requirements.md

Status: closed (requirements.md revised with the host-registry decision; Harbor dropped)
Labels: `wayfinder:grilling` (HITL)
Assignee: s537330
Blocked by: [005](005-grilling-bootstrap-lifecycle.md), [006](006-prototype-bootstrap-skeleton.md), [007](007-grilling-deploy-conventions.md)
Map: [Dev cluster: wayfinder map](../map.md)

## Question

Revise `requirements.md` to match the decisions. Move in-cluster Harbor from nice-to-have to must-have. Record host-only HTTP, standard tooling, the idempotent bootstrap with teardown, and the out-of-scope list. Settle any remaining requirement gaps that the earlier tickets surface.

## Outcome

Harbor was not made a must-have. The user dropped it, and the requirements now use a host registry (`registry:3`) connected to kind, as in kind's local-registry guide. `requirements.md` records the must-haves, open questions, and an out-of-scope entry for Harbor and in-cluster registries.
