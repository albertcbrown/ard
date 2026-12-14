# Plan for #1032

## Implementation

### Steps
1. `internal/keymap/keymap.go` line 1: add a package comment directly above `package keymap`, starting "Package keymap", describing the remappable actions of the command center, their default keys and screen scopes (Screen, Action, allScreens).
2. `internal/keymap/keymap.go` line 14: add a comment directly above `const (` (the block with `ScreenGlobal`), starting "ScreenGlobal" or similar block comment, e.g. "The Screen values below name every scope an Action can belong to: ScreenGlobal, then one per screen or sub-mode of the command center." Comments only; no code change.
3. Run `gofmt -l internal/keymap`, `go vet ./internal/keymap`, `make lint test`.

### Network inputs
None.

### Test plan
- No new tests; comments only. Run `go test ./internal/keymap` and `make lint test`; expect pass.
- Check the docs scanner no longer reports the two findings (package comment present, const block documented).

### Risk
Low. Comments only, no protected paths, no interface or behaviour change.

### Size
S. Files: `internal/keymap/keymap.go`.
