---
role: engineer
status: done
attempt: 1
---
Replaces the unused error variable with a blank identifier on the second peekRole call in the worker's round function, which clears the ineffassign finding without changing behaviour. The plan has two steps and no new tests. Size S, risk low.

## Open issues
- Issue 1069 (errcheck in the same package) may also edit internal/worker/run.go, so the two branches could conflict if they land together.
