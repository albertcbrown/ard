---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The controller should keep a summary section in the pinned status issue body, between markers it owns. The section covers the running serve, the pause state, each loop's last and next tick, scanner health and the running jobs, and it updates only when something changes, at most every 5 minutes, through the effect layer. This is a change in the controller and docs that the engineer can plan and implement. Engineer is the only triage role in this repository.

## Routing
- triage:engineer: plan the marker-bounded body rewrite in the status code, the change-only and 5-minute rate-limited refresh through the effect layer (including the dry-run ledger entry), tests with the GitHub fake, and the updates to the proposal and operations docs.
- worker engineer: Go controller change with tests and docs; `make lint test` must pass.

## Open issues
- Other roles that would normally review a change like this (architect, product-manager, designer, documentation-planner) do not exist in this repository, so the engineer's plan also has to cover the docs and the rendered layout of the summary.
- Related open work: issue 1254 adds scanner failure detail to the status notice, and issue 1252 (the daily digest, which this issue leaves out of scope) may touch the same status and observability code. The engineer should keep the scanner-health rows compatible with issue 1254.
