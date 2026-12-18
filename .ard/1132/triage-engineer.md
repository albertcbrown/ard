---
role: engineer
status: done
attempt: 1
---
Refreshed against main: both flagged untagged switches (internal/ui/keys.go and internal/ui/view.go) are still present, and the existing plan still applies. It rewrites each as a tagged switch with no behaviour change, checked by make lint test. Size S, risk low.

## Open issues
None.
