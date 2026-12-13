# Plan for #843

## Implementation

### Steps
1. New file `internal/ui/keys_test.go` (package `ui`; a new file so it does not collide with #844's edits to open_test.go or ui_test.go). No production code changes.
2. `TestPRURL` (table-driven): call `PRURL(repo, n)` and compare with the expected string. Also add `TestIssueURL` beside it for symmetry.
3. `TestModelView`: build a model with the existing helpers `model(160, 50, fixed())` (or `New(...)` with a stub take func). Call `m.View()`. Assert `v.AltScreen` is true and that the view content is non-empty and contains the same text as `Render(m)`. Check the exact field holding the content on `tea.View` in `charm.land/bubbletea/v2` before writing the assertion.
4. `TestOpenBrowser`: the test must not launch a real browser.
   - Approach chosen: create `dir := t.TempDir()`. Write an executable `sh` script named `open` on darwin and `xdg-open` otherwise (choose with `runtime.GOOS`). The script writes `"$1"` to `dir/arg`, then exits 0. Call `t.Setenv("PATH", dir)`. The script's shebang is `#!/bin/sh`, so PATH does not need to carry anything else.
   - Call `OpenBrowser("https://example.com/x")`. Assert the error is nil. Poll with a short deadline (about 2s) until `dir/arg` holds the URL.
   - Failure case: with `PATH` set to an empty temp dir, `OpenBrowser` returns a non-nil error.

### Network inputs
None.

### Test plan
- `TestPRURL` in keys_test.go: ("a/b", 5) gives `https://github.com/a/b/pull/5`. `TestIssueURL`: ("a/b", 7) gives `https://github.com/a/b/issues/7`.
- `TestModelView` in keys_test.go: AltScreen is true and content is non-empty and equals `Render(m)`.
- `TestOpenBrowser` in keys_test.go: the stub receives the URL; with no opener on PATH the call returns an error.
- Command: `go test ./internal/ui/ -run 'PRURL|IssueURL|ModelView|OpenBrowser' -race`, then `make lint test`.
- Edge cases: the script is written with mode 0o755. The poll avoids a race with the background `Wait` goroutine.

### Risk
Low. Test-only, no protected paths, no public interface change. Minor risk of flakiness from the async stub, which the polling mitigates.

### Size
S. Files touched: `internal/ui/keys_test.go` (new, about 70 lines).
