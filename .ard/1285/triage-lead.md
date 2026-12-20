---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported one errcheck finding: an unchecked deferred Close on a read-only file in the controller-log tail helper of the UI package. The fix is narrow and local, with no change to behaviour or interfaces, so only the engineer needs to plan it.

## Routing
- triage:engineer: pick the idiomatic way to handle or explicitly discard the Close error on a read-only file, and confirm that make lint test passes.
- worker engineer: one-line change in internal/ui/ctllog.go.

## Open issues
- Open issue 1265's plan also names internal/ui. The two changes should not conflict, but they may touch the same package at the same time.
