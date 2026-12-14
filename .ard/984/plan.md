# Plan for #984

## Implementation

### Steps
1. New file `internal/ui/issuelist_bar_test.go` (package `ui`, new). Add `TestChecked` (table: `checkbox(true)` is `"[x]"`, `checkbox(false)` is `"[ ]"`) and `TestIlBarRows`. Reason: runs `checkbox` and `ilBarRows` (`internal/ui/issuelist.go:562,584`).
   - `TestIlBarRows` builds `m := listModel(60, 20)` (existing helper in `issuelist_test.go`), sets `m.il.bar = true`, `m.il.statuses = map[string]bool{"running": true}` and `m.il.label = "bug"`, then calls `ilBarRows(m, 60, 20)`.
   - Assert: row 0 contains "Filter"; the "status: running" row contains "[x]"; the "status: failed" row contains "[ ]"; the "label: bug" row contains "[x]"; the "label: docs" row contains "[ ]"; every row has `lipgloss.Width` <= 60 (use whatever width helper the package's tests already use, e.g. `ansi.StringWidth`).
   - Second case: small height (`h=3`) with `m.il.barSel = 5`. Assert `len(rows) == 3` and that the item at index 5 is the last row, which exercises the scroll window (`top`).
   - Third case: `renderIssueList` with `m.il.bar=true` returns the bar rows (optional; the function is already called there).
2. New file `internal/ui/detail_jobname_test.go` (package `ui`, new). Add `TestJobName`: `snapshot.TimelineEntry{Stage: "triage", Role: "engineer"}` gives `"triage:engineer"`; empty entry gives `":"`. Reason: runs `jobName` (`internal/ui/detail.go:202`).
3. Use new files only, and do not edit existing test files, because #983 and #985 touch the same package. Use unique test names. Before finishing, grep `internal/ui/*_test.go` for name clashes.
4. No production code changes.

### Network inputs
None.

### Test plan
- Command: `go test ./internal/ui/ -run 'TestChecked|TestIlBarRows|TestJobName' -v`, then `make lint test`.
- Coverage check: `go test -coverpkg=./... -coverprofile=/tmp/c.out ./internal/ui/ && go tool cover -func=/tmp/c.out | grep -E 'checkbox|ilBarRows|jobName'` should show 100% for each.
- Edge cases: no labels in the snapshot (only status rows), `h=1` (`room` clamps to 1), `barSel` beyond the item count (no panic).
- Failure cases: none; these are pure functions.

### Risk
Low. Test-only change, no protected paths, no interfaces, no concurrency. A merge conflict is possible with #983 and #985 only if they add the same test names.

### Size
S. Files: `internal/ui/issuelist_bar_test.go` (new), `internal/ui/detail_jobname_test.go` (new).
