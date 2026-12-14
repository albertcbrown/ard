---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
A docs-only correction to the onboarding runbook: the token-cap statement and the caveats that point at older tracking issues need checking against the current code and proposal, then updating. It touches one runbook file, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm against the code and docs/proposal.md how the per-day token setting works today and whether the work tracked in #54 and #59 has landed, then list the exact edits to docs/runbooks/onboard-repo.md.
- worker engineer: edit the runbook text; no code changes.

## Open issues
- The runbook lives under docs/runbooks/, not docs/site/, so it is probably not in the mkdocs nav and likely needs no mkdocs.yml change.
- #948 also covers configuration.md and the token budget code. The two should describe the per-day token setting the same way.
