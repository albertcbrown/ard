# Plan for #481

## Implementation

### Steps
1. `internal/closeout/next.go` (~line 18): add `// String returns the entry in the "stage:role" form that the role file's next list uses.` directly above `func (n NextReq) String() string`. Reason: undocumented exported method.
2. `internal/closeout/plan.go` (~line 14): add a comment above the `const (` block that holds `OutcomeDone`, starting with `// OutcomeDone and the constants after it are the Outcome values close-out can decide.` Keep the existing per-constant comments. A block comment must sit directly above `const (`.
3. `internal/closeout/closeout.go` (~line 153): add a comment above the `const (` block that holds `PhasePrepared`, starting with `// PhasePrepared and the constants after it are the Phase values, in the order close-out moves through them.`
4. Comments only. No code, signature or behaviour change.

### Network inputs
None.

### Test plan
- No new tests. Comments cannot change behaviour.
- Run `make lint test`. It must pass as before.
- Re-run the docs scanner (or check by eye) that the three findings are gone.
- Edge case: gofmt must stay clean (`make fmt`); each comment must sit directly above its declaration with no blank line between.

### Risk
Low. Comment-only change in one internal package. It touches no protected paths, public interfaces, migrations, security-sensitive code or concurrency.

### Size
S (about 6 changed lines). Files: `internal/closeout/next.go`, `internal/closeout/plan.go`, `internal/closeout/closeout.go`.
