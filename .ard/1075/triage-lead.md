---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found six nolint:errcheck directives on deferred transaction rollbacks in the state package, five in jobs.go and one in usage.go. The fix is narrow: handle or explicitly discard the rollback error and drop the directives. Only the engineer needs to plan it.

## Routing
- triage:engineer: choose one rollback-handling pattern for the six call sites and plan the lint and test run.
- worker engineer: small code change in internal/state with no change to behaviour or interfaces.

## Open issues
- Issue 1063 (errcheck findings in internal/state) touches the same package, but its plan names different files. The two should not conflict, though the engineer may want both to use the same pattern.
