---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found one ST1013 finding in a kube executor test file: a numeric HTTP status is used where the named net/http constant should be. The fix is a one-line change in test code with no behaviour change, so it needs only the engineer.

## Routing
- triage:engineer: confirm the single line to change in the kube executor tests and that make lint test passes.
- worker engineer: replace the numeric status literal with the net/http constant.

## Open issues
- Issue 1131 also targets the kube executor package but names a different file (roleimage.go), so the two should not conflict.
