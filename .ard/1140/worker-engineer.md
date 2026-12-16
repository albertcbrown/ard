---
role: engineer
status: done
attempt: 1
---
Simplifies a boolean comparison in the Claude output parser to clear staticcheck S1002. Behaviour is unchanged.

## Changes
- internal/agent/claude/parse.go: `a.resetsAt.IsZero() == false` became `!a.resetsAt.IsZero()`.

## Testing
Ran `go test ./internal/agent/claude/...`; it passes. No new tests, since the rewrite is logically identical. I did not run `make lint`.

## Open issues
None.
