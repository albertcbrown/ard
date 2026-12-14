---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This is the last part of the log controls split. It adds the `m` key, which places a marker line at the end of a live log in the shared log viewport. Marks are kept by entry sequence, outside the log entries, and are dropped on job switch. Parts 1 to 4 are already on main: the shared viewport in internal/ui/logview.go, wrap, full screen, and the filter (d2aea83). So this can start now. The design was reviewed under the parent issue, so it needs only the engineer's plan.

## Routing
- triage:engineer: implementation steps for marks in the shared viewport: how they survive trimming and tail merges, the toast on finished logs, key map registration, footer and help hints, goldens and the docs/proposal.md update.
- worker engineer: a small UI change in internal/ui with key tests and goldens.

## Open issues
- engineer is the only triage role this repository defines, so no product, design or documentation planner adds a section. The user-visible design is already settled in the parent issue.
- The parent's design says docs/proposal.md is updated in the same PR. Open issue 954 also touches internal/ui/jobpage.go and internal/ui/scannerpage.go, so the two may conflict when merged.
