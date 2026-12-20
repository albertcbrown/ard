---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Extends the daily digest with three new sections (shipped work, items waiting on a person, and rollout progress metrics) built from local state and the mirror, plus the matching proposal and operations docs. The engineer is the only triage role in this repository, so it plans the data sources, rendering, caps and tests, and the engineer worker implements it.

## Routing
- triage:engineer: implementation steps for the new sections in internal/digest, which local state and mirror data feed them without extra per-issue GitHub calls, the 20-row caps, the no-free-text test, and the docs updates.
- worker engineer: code change in the digest package with table-driven render tests, a loop test against the GitHub fake, and updates to docs/proposal.md and docs/site/operations.md.

## Open issues
- The change is user-visible output and touches documented behaviour, but no product-manager, designer, architect or documentation-planner triage role exists here, so the engineer's plan has to cover the section wording and the docs.
- The median time from pending to PR opened and the per-issue cost may need data that local state does not keep yet. If so, the engineer's plan should say so, and recording it may count as a change to stored data.
- Related open work: #1253 (status issue body live summary) also changes what is reported on the status issue. The two changes may touch shared rendering code.
