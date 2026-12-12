# Plan for #815

## Implementation

### Steps
1. `internal/hoststat/types.go` (const block at line 11, `LevelUnknown`..`LevelCrit`): add a comment directly above `const (` that starts with the name of the first constant, e.g. `// LevelUnknown, LevelOK, LevelWarn and LevelCrit are the values of Level, from no fresh reading up to critical.` Comment only, no code change. This satisfies the docs scanner, which wants a block comment starting with a name in the block.

### Network inputs
None.

### Test plan
- No new tests; no behaviour change.
- Run `make lint test`; both must pass. Re-run the docs scanner if available: the `LevelOK` finding should clear.
- Edge case: if #768 also edits types.go, rebase; the edits are in different places.

### Risk
Low. Comment only. No protected paths, public interfaces, migrations or security code.

### Size
S (about 2 changed lines). Files: `internal/hoststat/types.go`.
