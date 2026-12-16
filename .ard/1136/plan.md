# Plan for #1136

## Implementation

### Steps
1. `internal/scanner/engine_agent.go` line 68, in `NewAgentEngine`: change `d.ExecDeps = d.ExecDeps.withDefaults()` to `d.ExecDeps = d.withDefaults()`. The left side must keep the field name, because it is an assignment to the embedded struct. `withDefaults` is defined only on `ExecDeps` (`internal/scanner/engine_exec.go:55`), and `AgentDeps` has no method of that name. The promoted call therefore resolves to the same method, and behaviour is unchanged.

### Network inputs
None.

### Test plan
- No new tests: the change is a refactor with no behaviour change.
- Run `go test ./internal/scanner/...`, then `make lint test`. Expect the QF1008 finding to be gone.
- Edge case: confirm with `grep -n withDefaults internal/scanner/*.go` that `AgentDeps` still defines no method of that name.

### Risk
Low. One line, no public interface change, no protected paths, no concurrency or security-sensitive code.

### Size
S. One file touched: `internal/scanner/engine_agent.go`, one changed line.
