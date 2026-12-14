---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found unchecked error returns in one package, internal/executor/workspace, across its production and test files. This is a narrow internal cleanup with no user-visible change, so it only needs engineer planning and the engineer worker.

## Routing
- triage:engineer: decide for each finding whether to handle, log or explicitly discard the error (best-effort cleanup calls versus real failures), and say how to confirm with golangci-lint and the package tests.
- worker engineer: small code change within a single package, plus test helpers that fail on setup errors.

## Open issues
- Several findings sit in best-effort cleanup paths (removing directories, pruning worktrees, deferred closes). Handling them strictly could change cleanup behaviour, so the plan should choose explicit discards or logging there, not new failure paths.
- Sibling lint issues 931 and 933 cover other packages and do not overlap with this one.
