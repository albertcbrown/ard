---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Part 4 of the mirror series adds change events from the mirror, a dispatcher that wakes loops through the existing debounced wake path, moves the approvals watch and unblock release onto mirror data, and pauses claims while the mirror is stale. Parts 1 to 3 (conditional GETs, the mirror and poller, and the write-through decorator) are already on main, so nothing blocks it. The only triage role in this repository is engineer, so it writes the whole plan.

## Routing
- triage:engineer: implementation steps and test plan across internal/mirror, internal/controller (approvals watch, wake dispatch, claim gating), the effects write-through and the dashboard's stale indicator, plus the docs/proposal.md update. Fake-clock tests are needed for wake timing and the stale pause.
- worker engineer: code change with unit tests and the design-doc update.

## Open issues
- The change spans several packages and changes when loops are allowed to claim work. No architect or product-manager triage role exists here, so the engineer's plan has to cover those design points too. Reviewers should pay close attention to the stale-pause gating and to keeping the release behaviour exactly as it is today.
- Parts 5 and 6 are out of scope. The plan should leave room for them without building them.
