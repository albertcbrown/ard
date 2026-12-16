---
role: engineer
status: done
attempt: 1
---
Replaces the two `first.Sub(time.Now())` expressions in `TestNextAtCountsDown` (internal/controller/scheduler_test.go, lines 421 and 426) with `time.Until(first)`. Size S, risk low: test-only and behaviour-neutral.

## Open issues
- Another open issue also plans edits to internal/controller/scheduler_test.go, so a minor merge conflict is possible.
