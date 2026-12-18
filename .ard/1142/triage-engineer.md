---
role: engineer
status: done
attempt: 1
---
Replaces the two `first.Sub(time.Now())` expressions in `TestNextAtCountsDown` (internal/controller/scheduler_test.go, lines 421 and 426) with `time.Until(first)`. Re-checked against current main: the lines are unchanged. Size S, risk low: test-only and behaviour-neutral.

## Open issues
None.
