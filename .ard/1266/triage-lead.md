---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The drift detection and the command center notice this issue documents have now merged, and the code is in the tree under internal/starterdrift and internal/servecmd. That makes this a docs-only change that can start now. The engineer plans the page-by-page edits against the shipped code, and the worker engineer makes them.

## Routing
- triage:engineer: page-by-page steps for the operations, command center, keys and troubleshooting pages. Each drift state, the lock-file logic, the starter check row and the update key must be checked against internal/starterdrift and internal/servecmd/starterdrift.go. Includes the make docs-check run.
- worker engineer: edits under docs/site only, no code changes.

## Open issues
- The earlier blocked routing waited for issues 1264 and 1265. Both are now merged, and the drift code is present in the repository.
- Open issue 1269 also edits docs/site/operations.md, so a merge conflict is possible if both land around the same time.
