---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Adds a low-disk gate to the job pool: below a free-space threshold the pool admits no new jobs, lets running jobs finish, and resumes once space recovers past a higher threshold. The change also adds a log event, a 'Needs you' item, a status-issue line and a proposal update. The host sampler it builds on (internal/hoststat, from #765) is already in the tree, so the engineer can plan and implement it now.

## Routing
- triage:engineer: plan the new pool reason, the hysteresis state, how the sampler is wired in (including the k8s executor case), the UI and status-issue surfacing through the effect layer, table tests with a fake probe, and the docs/proposal.md pool-section edit.
- worker engineer: Go change in internal/pool and its callers, with unit tests and the docs update.

## Open issues
- The change touches several packages: pool, hoststat wiring, the UI 'Needs you' list and the status issue. Only the engineer triage role exists, so it must also settle the design questions an architect would normally cover. These include where the hysteresis state lives and which volumes count under the k8s executor.
- The thresholds (2 GiB to pause, 3 GiB to resume) are fixed in the issue. Making them configurable would mean changing the config schema, and the issue does not ask for that.
