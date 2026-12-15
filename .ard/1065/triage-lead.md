---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported unchecked Close errors in four files of the internal/state/sqlitex package, two of them tests. Handling or explicitly discarding those errors is a narrow change inside one package with no behaviour change, so it needs only the engineer's plan and the engineer worker.

## Routing
- triage:engineer: decide, per call site, whether to propagate, log or explicitly discard the Close error, and confirm that make lint test passes.
- worker engineer: code change confined to internal/state/sqlitex.

## Open issues
- The previous triage attempt failed on a controller-side outside_write check, not on the routing itself. If it happens again, a maintainer should look at the job's sandbox home directory.
