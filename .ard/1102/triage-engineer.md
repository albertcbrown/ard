---
role: engineer
status: done
attempt: 1
---
Rewrites the eight flagged negated conditions in internal/closeout/plan_test.go and internal/closeout/rolefile.go using De Morgan's law, with no change in behaviour. The plan has five steps and relies on the existing tests plus `make lint test`. Size S, risk low.

## Open issues
None.
