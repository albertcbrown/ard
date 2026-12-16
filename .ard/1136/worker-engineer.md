---
role: engineer
status: done
attempt: 1
---
Removes the redundant embedded-field selector in `NewAgentEngine` so staticcheck QF1008 no longer fires. Behaviour is unchanged: the promoted `withDefaults` resolves to the same `ExecDeps` method.

## Changes
- `internal/scanner/engine_agent.go`: `d.ExecDeps = d.withDefaults()` replaces `d.ExecDeps = d.ExecDeps.withDefaults()`.

## Testing
Ran `go test ./internal/scanner/`; it passes. `AgentDeps` defines no `withDefaults` method (grep confirmed), so the promoted call is unambiguous. I did not run `make lint`, so the QF1008 finding going away is not confirmed.

## Open issues
None.
