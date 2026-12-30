# 018 — Measure footprint

**What to build:** Measure memory and disk use for a fresh cluster without Harbor, and record a recommended free-disk figure in the requirements. This is research, not code.

**Blocked by:** [014](014-idempotent-up.md)

**Status:** ready-for-agent

- [ ] Measure memory and disk for a fresh `devkube` cluster with Traefik and the registry running, plus the sample app from [016](016-developer-loop-with-sample-app.md).
- [ ] Record the measurements and the recommended free-disk figure in [requirements.md](../../../requirements.md), replacing the open question.
- [ ] Note that the earlier reading included Harbor and unrelated developer volumes, so it is not used.
