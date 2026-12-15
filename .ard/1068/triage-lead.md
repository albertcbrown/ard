---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found one unchecked error: a `fmt.Sscanf` return value in the blocker-row helper in internal/ui/related.go. The fix is local to one function, so only the engineer needs to plan it.

## Routing
- triage:engineer: decide how a failed parse should be handled (leave Number at zero, or explicitly discard the error) and plan a unit test for a blocker name that does not parse.
- worker engineer: small code change in internal/ui with a test, checked by `make lint test`.

## Open issues
- Sibling lint issues also touch internal/ui (the ineffassign group, #1070). They may edit the same package, but no overlap is expected in this function.
