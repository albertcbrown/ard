# Plan for #1140

## Implementation

### Steps
1. `internal/agent/claude/parse.go` line 207: change `a.resetsAt.IsZero() == false` to `!a.resetsAt.IsZero()`, giving `if i.ErrorCode == "credits_required" || !a.resetsAt.IsZero() || a.typed.scope != "" {`. This clears staticcheck S1002 and does not change behaviour.

### Network inputs
None.

### Test plan
- No new tests: the rewrite is logically identical. Existing rate-limit coverage in `internal/agent/claude/parse_test.go` and `limit_parse_test.go` must still pass.
- Run `go test ./internal/agent/claude/...`, then `make lint test`. Expect no S1002 finding in `internal/agent/claude`.

### Risk
Low. It is a one-expression boolean simplification with no public interface, migration, security or concurrency impact. It touches no protected paths. Issue #1148 (unused code) is in the same package, so a small merge conflict is possible but unlikely.

### Size
S (1 changed line). Files: `internal/agent/claude/parse.go`.
