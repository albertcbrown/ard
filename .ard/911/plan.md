# Plan for #911

## Implementation

### Steps
1. `internal/keymap/keymap.go` (after `ScreenLog` `match_next`, ~line 130): register `sc(ScreenLog, "mark", "insert a marker at the end of a live log", "m")`. `m` is not a global key on view 3 (checked against the other `ScreenMasterDetail`/`ScreenGlobal` entries; the worker re-checks with `Validate` via the keymap tests). Add "mark" to the case list in `logAct` (`internal/ui/logview.go:242`).
2. `internal/ui/logview.go` (new, no change to `logEntries`): add `type logMarks []uint64` (entry sequence numbers, ascending, capped at 50, oldest dropped) with methods `add(seq uint64) bool` (ignores a repeat of the last seq, so pressing `m` twice with no new output does not stack) and `prune(firstSeq uint64)` (drops marks older than the oldest held entry, so trimming cleans up). Add `func insertMarks(lines []string, seqs []uint64, marks logMarks, w int) ([]string, []uint64)`: after the last line whose seq equals a mark, insert one line `dimStyle.Render("── mark ──…")` (ASCII `--` when `m.ascii`; width `w-4`, built with `Trunc`/`Clean`-safe text) carrying the same seq, so `seqs` stays aligned with `lines` and the anchored position (`anchorIndex`, `setTop`) keeps working. Marks are inserted after the filter, so a filter never hides them (`keepStyledMatching` is not applied to them).
3. `internal/ui/model.go`: add `logMarks logMarks` (Log tab) and `jobMarks logMarks` (job page) beside `logFilter`. Reset `logMarks` where the job switches (`logRefresh`, logtab.go:~120, next to `m.logFilter.clear()`), and `jobMarks` where `m.jobVP = logViewport{...}` is reset (jobpage.go:137, 687, 705, 757). Never touch `logEntries` or `mergeTail` (logtab.go:~163): marks are stored outside them.
4. `internal/ui/logtab.go`: in `logAllLines` (line ~318) call `insertMarks` on the output of `renderLogMode` inside the cache closure, and add `m.logMarks` (join of seqs) to the cache key string so a new mark is a miss and a scroll is a hit. Call `m.logMarks.prune(first)` in `trimLog`/`mergeTail` callers (`onLogLoaded`, after `m.mergeTail`/`m.trimLog`). In `logKeyPress` (line ~445), after `filterAct` and before `handle`, add: `if act == "mark" { m.markKey(&m.logMarks, m.logState == LogRunning, lastSeq) ; return true }`. New helper in logview.go: `func (m *Model) markKey(ms *logMarks, live bool, last uint64)`: if `!live` → `m.setToast("marks are only for live logs")`; if `last == 0` (no entries yet) → `m.setToast("nothing to mark yet")`; else `ms.add(last)`. With autoscroll on the view follows the end and shows the mark; with it off the view stays still (the mark has the seq of an existing entry).
5. `internal/ui/jobpage.go`: same for the job page. In `jobKey` (line ~181) handle `"mark"` with `m.jobLive && m.jobIsLog()` as `live` and `m.jobLog.entries[last].Seq` as last; apply `insertMarks` in `jobLines` (line ~662) and add `m.jobMarks` to the key at line ~633. `jobKey` has a value receiver, so write the helper result back to `m`. Prune after the job page's tail merge.
6. `internal/ui/scannerpage.go`: the run log has no entry sequence beyond `scSeqs`/`replaceTail`; do not add marks there. In `scannerKey` (line ~242) `m` shows the toast "marks are only for live job logs". If the worker finds the scanner log already has stable per-line seqs and a live flag, marks may be offered there instead; note it in the PR.
7. Hints: `internal/ui/help.go` (line 26 Log tab row and the three blocks at ~311, ~416, ~473) add `{mark}  mark the end of a live log`; footer hint is left alone (the footer shows at most `s w f /`, per the design). Update the in-pane `hints()` (masterdetail.go) only if it lists `w`/`f`.
8. `docs/proposal.md`: in the view 3 Log tab, job page and scanner page sections, document `m` (live logs only, stored by sequence, dropped on job switch, toast on finished logs).
9. Goldens: regenerate any help goldens under `internal/ui/testdata` that change (use the repository's golden update flag, found in the existing golden test helper), and add the new ones named in the test plan.

### Network inputs
None.

### Test plan
Command: `make lint test` (or `go test ./internal/ui ./internal/keymap`). All offline.
- `TestMarksAddDedupAndCap` (logview_test.go): add same seq twice → one mark; 51 adds → 50 kept, oldest dropped.
- `TestInsertMarksAlignment`: marks at seqs 2 and 5 → a marker line follows the last line of each entry (wrapped entries included), `len(lines)==len(seqs)`, marker carries that seq.
- `TestMarkSurvivesTailMerge` (logtab_test.go): live log, press `m`, `mergeTail` with an overlapping window adding entries → mark still follows the same entry, entries unchanged (no fake entry in `logEntries`).
- `TestMarkSurvivesTrim`: add entries beyond `logMaxEntries` after the mark → mark pruned only once its entry is trimmed; a mark on a retained entry stays; with autoscroll off the anchored top line does not move.
- `TestMarkFinishedLogToast`: `logState == LogRedacted`, key `m` → toast text set, no marks. Same on a non-live job page file.
- `TestMarkEmptyLogToast`: live, no entries → "nothing to mark yet".
- `TestMarkDroppedOnJobSwitch`: change `logKey` via `logRefresh` → `logMarks` empty.
- `TestMarkWithFilter`: filter hides the marked entry's neighbours, the mark line still shows; `v` raw mode shows marks too.
- `TestMarkKeyNotGlobal` / keymap `Validate` test: `m` registers without a clash.
- Cache: scroll is a hit, adding a mark is a miss (existing `linesCache` test style).
- Goldens: Log tab with a mark in a live log at 100, 120 and 160 columns, full screen at 80, job page at 80 and 120; scanner page toast at 80.
- Edge: `m` while typing a filter is typed text (typing is handled before `logKeyPress`).

### Risk
Low. UI-only, no migrations or security-sensitive code; `mergeTail` and `logEntries` are untouched. Public interface: one new key (`m`) in the key map and help text. Goldens and the shared `linesCache` key are the places that can regress. No `merge.protected_paths` files are touched as far as the plan names them; the worker should check `.ard/config.yaml`.

### Size
M (about 200 to 250 changed lines including tests and goldens). Files: internal/keymap/keymap.go, internal/ui/logview.go, logtab.go, jobpage.go, scannerpage.go, model.go, help.go, internal/ui/testdata/*.golden, tests in internal/ui, docs/proposal.md.
