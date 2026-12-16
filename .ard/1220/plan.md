# Plan for #1220

## Implementation

### Steps
1. `internal/ui/issuelist.go` line 39: delete `var ilSortNames = [ilSortCount]string{...}` and the blank line after it. Grep shows no references; `ilSortCount` stays (used at line 286). Reason: lint `unused`. Do not delete the comment of the following `ilStatusOrder` var.
2. `internal/ui/logview.go` line 76: delete `func (v *logViewport) resetX() { v.hoff = 0 }` and its trailing blank line. No callers anywhere (the horizontal offset is reset by other paths already). Reason: lint `unused`.
3. Run `make fmt lint test`; confirm no new unused findings (e.g. the `hoff` field is still used by `scrollX`).

### Network inputs
None.

### Test plan
- No new tests: pure dead-code removal.
- Run `make lint test` (and `go build ./...`); expected: lint reports neither finding, all `internal/ui` tests pass.
- Failure case: if the build fails on a missing symbol, a reference was missed; restore it rather than widening the change.

### Risk
Low. Unexported symbols in one package with no references; no protected paths or interfaces. Issue #1209 (ansi bump) and #1132 (internal/ui/keys.go, view.go) touch the same package but not these lines; a rebase may be needed.

### Size
S (about 4 changed lines). Files: internal/ui/issuelist.go, internal/ui/logview.go.
