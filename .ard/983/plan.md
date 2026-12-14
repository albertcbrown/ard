# Plan for #983

## Implementation

### Steps
1. `internal/ui/related_test.go`: add `TestWithRelated`. Build `m := detailModel(120, 40, 1)`, then `m = m.WithRelated(&fakeRelated{rel: sampleRelated()})` (existing fake and fixture). Assert `m.related` is the source passed in. Press a key that runs `loadDetailRelated` (use the existing `relKey`/`jrun`-style helper that feeds the returned cmd back, or call `m.loadDetailRelated()` and run the cmd, then `m.Update(relatedLoadedMsg)`) and assert the fake recorded one call for issue 1 and the panel shows "open blocker". Also assert `WithRelated(nil)` clears the source (`m.related == nil`). Reason: existing tests set `m.related` directly (`relatedModel`) and never call the method.
2. `internal/ui/related_test.go`: add `TestBlockerRow`, table-driven over `blockerRow(snapshot.Blocker{...})`: `#741` (Number 741, Repo ""), `acme/lib#4` (Repo `acme/lib`, Number 4), name without `#` (Number 0, Repo ""), plus State and Reason copied through (`closed`/`completed`); Kind is `RelBlockedBy`. Add a second case through `Model.relatedRows()` with `related == nil`, a detail issue whose snapshot entry has `Blockers` (build from `detailModel(80, 30, 1)` and set `m.snap.Open[0].Blockers`), and assert the rows equal the blockerRow output. Check `snapshot.Blocker` field names in internal/snapshot first.
3. `internal/ui/jobpage_test.go`: add `TestJobScrollByRemappedKeys`. `jobKey` sends scroll keys to `logAct` first, so `jobScrollBy` runs only when the `ScreenLog` scroll actions do not own the key. Use `keymap.NewKeyMap(map[keymap.Screen]map[string][]string{keymap.ScreenLog: {"scroll_down": {"ctrl+j"}, "scroll_up": {"ctrl+k"}, "scroll_page_down": {"ctrl+n"}, "scroll_page_up": {"ctrl+p"}}})` (pick keys that pass `Validate`; see `remapped` in `keys_remap_test.go`). Open a file with 100 rows as in `TestJobFileScroll` (`openedJob`, `press(m, "enter")`, `jrun`), apply `WithKeyMap`, then press `down` x2 -> top 2, `up` -> 1, `pgdown` -> `fileRows(24)-1` more, `pgup` back, and clamp at 0 and at `len(m.jobText)-fileRows(24)`. Also assert `jobScrollBy` does nothing when `jobView` is false (call `m.jobScrollBy(5)` on a model with `jobView=false`; top stays 0).
4. Run `go test -coverprofile=/tmp/c.out ./internal/ui && go tool cover -func=/tmp/c.out | grep -E "WithRelated|jobScrollBy|blockerRow"`: all three above 0%. Then `make lint test`.

### Network inputs
None.

### Test plan
- `TestWithRelated` (related_test.go): sets and clears the source; one `Related` call per issue; panel shows loaded rows.
- `TestBlockerRow` (related_test.go): the table above; expected Repo/Number/State/Reason as listed.
- `TestJobScrollByRemappedKeys` (jobpage_test.go): scroll by line and page with ScreenLog keys remapped; clamps at both ends; no-op outside the file view.
- Command: `make lint test` (or `go test ./internal/ui`).
- Edge cases: blocker name with no `#`; `#` at index 0 (no repo); short file that cannot scroll.
- Failure case: if `keymap.NewKeyMap` rejects a chosen key, pick another unbound key.

### Risk
Low. Test-only change, no production code, no protected paths, no public interface change. Issues 984 and 985 also edit internal/ui test files (985 names detail_test.go), so keep additions in new functions at the end of related_test.go and jobpage_test.go to limit merge conflicts.

### Size
S. Files: internal/ui/related_test.go, internal/ui/jobpage_test.go.
