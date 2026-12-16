# Plan for #1217

## Implementation

### Steps
1. `internal/merger/candidates.go`: delete the `facts` struct (lines 15-22, including its doc comment). A search of `internal/merger` (including the `integration`-tagged `integration_test.go`) finds no other use of `facts`. The imports `github` and `prgate` are still used by `parseBranch` and `recheck`, so no import changes are needed.
2. Run `make lint test`. Confirm that `unused` reports nothing for `internal/merger`.

### Network inputs
None.

### Test plan
- No new tests: this is a dead-code removal with no behaviour change.
- Run `make lint test`. Also run `go vet -tags integration ./internal/merger/` to confirm the tagged file still compiles.
- Failure case: if the build fails on an undefined `facts`, restore the type and re-check for references.

### Risk
Low. The type is unexported and unreferenced, and it touches no protected paths or public interfaces.

### Size
S (about 9 lines removed). Files touched: `internal/merger/candidates.go`.
