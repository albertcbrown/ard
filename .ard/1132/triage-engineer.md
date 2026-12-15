---
role: engineer
status: done
attempt: 1
---
Rewrites the two untagged switches flagged by staticcheck in internal/ui (keys.go and view.go) as tagged switches, with no behaviour change. The plan has three steps, verified by make lint test. Size S, risk low.

## Open issues
None.
