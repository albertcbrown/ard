# Plan for #908

## Implementation

### Steps
1. `internal/ui/model.go` (new field): add `logPrefs logPrefs` to `Model`. In `internal/ui/logview.go` (new type): `type logPrefs struct{ wrap wrapMode }` with `type wrapMode uint8` (`wrapMixed` = zero value = today's mix: thinking/text wrap, tool and others cut; `wrapOn`; `wrapOff`). Add `func (p logPrefs) wraps(kind itemWrap) bool` and a single `const defaultWrap = wrapMixed` so the owner's later default pick is a one-line change. `w` toggles: from wrapMixed it goes to wrapOn, then wrapOn and wrapOff alternate (mixed is not reachable again in a session). Shared by value on the Model for the session; never reset on job switch (autoscroll in `logVP/jobVP/scVP` stays per view).
2. `internal/ui/logview.go`: extend `logViewport` with `hoff int` (horizontal cell offset, used only when wrap is off) and methods `scrollX(d, maxW int)` (clamp 0..maxW) and `resetX()`. Extend `logViewport.handle` (or add `handleX`) for new actions `scroll_left` / `scroll_right` (step 8 cells; ignored when wrap is effectively on for every kind). Change `indicator(grows bool, w int)` to `indicator(grows bool, p logPrefs, w int)` and render `Wrap:On` when wrap is on, `Wrap:Off` dim when off, and `Wrap:Mixed` (dim) for the default mix; update the three callers (`logtab.go` logTabLines, `jobpage.go` fileView, `scannerpage.go` runLogView). Extend `logAct` to return `wrap`, `scroll_left`, `scroll_right`.
3. `internal/ui/logtab.go`: change `renderLogItems(items, trimmed, w)` to `renderLogItems(items, trimmed, w, p logPrefs)`. Per item, wrap if `p.wraps(it)` (`logItem.wrap` stays the "mixed" default flag). The issue requires the cache key to gain wrap and offset, so store lines already cut and key on `p.wrap` and `hoff`. Cut path: `ansi.Cut(text, hoff, hoff+tw)` on the `Clean`ed text; the " ts glyph label" head stays fixed; if the cut starts inside a wide rune, replace the leftover half cell with a space (compare `ansi.StringWidth(cut)` to `min(tw, textW-hoff)` and pad; also prefix a space when the char at hoff is the second half of a wide rune). Put this in a new helper `cutPad(text string, off, w int) string` in `logview.go`. Wrap-off items longer than `tw` are cut; short ones render as before. Add `wrapText`-width max helper `maxTextW(items)` to bound `hoff` (clamp so the last column of the longest line can be reached).
4. `internal/ui/logtab.go`: `logAllLines` key adds `"|", m.logPrefs.wrap, "|", m.logVP.hoff`; pass `m.logPrefs` to `renderLogItems`. `logKeyPress` handles `wrap` (toggle `m.logPrefs`, reset `m.logVP.hoff` when switching to wrap on) and `scroll_left/right` (call `m.logVP.scrollX`). Wrap reflows on resize automatically (width is already in the key). Because a toggle changes line counts, re-anchor is already by seq so the position holds.
5. `internal/ui/jobpage.go`: `jobLines` — when wrap is on, wrap each line of `jobBody()`/prompt header with `ansi.Wrap(Clean(l), w, "")` giving repeated seq numbers; when off, leave lines whole and have `fileView` apply `cutPad(Clean(l), jobVP.hoff, w-4)` instead of `Trunc` (default mix: non-log files keep today's `Trunc`; mixed counts as cut for them). Add `m.logPrefs.wrap` and `jobVP.hoff` to `jobLinesKey` and, for the non-live branch, cache through `m.jobCache` with a new key including `jobID`, `jobFile`, width, wrap. Handle `wrap`, `scroll_left`, `scroll_right` in `jobKey` next to the existing `logAct` branch; note `jobKey` returns a Model copy, so set `m.logPrefs` before returning. Reset `jobVP.hoff` in `openFile` (where `m.jobVP` is reassigned, line ~630, 647, 699).
6. `internal/ui/scannerpage.go`: same treatment in `scLines` (wrap via `ansi.Wrap` with repeated seqs when wrap on; `runLogView` uses `cutPad` with `scVP.hoff` when off/mixed instead of `Trunc`), handle the three actions in `scannerKey`, reset `hoff` where `m.scVP` is reset (line ~266). Because `replaceTail` works on `scLogText`/`scSeqs`, wrap AFTER `replaceTail` at render (in `scLines`), not in the stored text.
7. `internal/keymap/keymap.go`: register in the `ScreenLog` scope beside the scroll actions: `sc(ScreenLog, "wrap", "toggle line wrap", "w")`, `sc(ScreenLog, "scroll_left", "scroll the log left (wrap off)", "left")`, `sc(ScreenLog, "scroll_right", "scroll the log right (wrap off)", "right")`. Check `ScreenMasterDetail` for `w`/`left`/`right` clashes (`Validate` in keymap tests); `w` is `why` on `ScreenAgents` only. Confirm with `go test ./internal/keymap`.
8. `internal/ui/help.go` (line ~26, ~308, ~411) and `mdFooter`/`hints()` in `masterdetail.go`: add `w wrap` and `←/→ scroll sideways (wrap off)`; fix any text claiming `←`/`→` or `w` do nothing on the Log tab. Update `docs/proposal.md` (view 3 Log tab, job page, scanner page; lines near 577–579) with `w` and `←`/`→`.
9. Tests and goldens (see Test plan). Regenerate goldens with the repo's `-update` flag (`ui_test.go:21`) and review the diff.

### Network inputs
None.

### Test plan
Command: `go test ./internal/ui ./internal/keymap` (then `go test ./...`).
- `TestCutPad` (`logview_test.go`): ASCII, CJK wide runes, offset landing mid-wide-rune (expects a pad space), offset beyond width (empty), width 0.
- `TestWrapToggleShared` : `w` on view 3, then open job page and scanner page; all show the same `Wrap:` state; autoscroll states stay per view.
- `TestWrapDefaultMixed`: zero `logPrefs` renders thinking/text wrapped, tool cut (matches today's output; existing goldens unchanged).
- `TestSidewaysScroll` (each of three views): `→` moves text left by 8, prefix (time/label) stays, `←` clamps at 0, keys do nothing when wrap on; wide-rune line scrolled by 1 gives padded cell.
- `TestLogCacheKeyWrapOffset` extending `TestLogCacheHitsAndMisses`: hit on scroll, miss on wrap change and on `hoff` change.
- `TestWrapReflowOnResize`: width change re-wraps with wrap on.
- `TestIndicatorWrap` : `Wrap:On` / dim `Wrap:Off` / mixed.
- Keymap: `Validate` passes with the new actions.
- Goldens: wrap on and wrap off for view 3 (100, 120, 160 columns), job page and scanner page (80, 120), plus one sideways-scrolled golden each.
- Failure/edge: empty log, single very long line, hoff clamp after wrap off with shorter buffer, key presses while `rows==0` (below 100 columns).

### Risk
Low–medium. UI only, no migrations or security-sensitive code. Public interfaces: `renderLogItems` and `indicator` signatures change (internal to package `ui`). Existing goldens must stay byte-identical for the default mix. Sanitising: text must go through `Clean` before `ansi.Cut`/`ansi.Wrap`. No protected paths expected; the worker should check `merge.protected_paths` in `.ard/config.yaml` before touching `docs/proposal.md`. `internal/ui/keys.go`/`help.go` may conflict textually with open #963, #959 and #941.

### Size
L (about 500–800 changed lines including goldens). Files: `internal/ui/logview.go`, `logtab.go`, `jobpage.go`, `scannerpage.go`, `model.go`, `help.go`, `masterdetail.go`, `internal/keymap/keymap.go`, `docs/proposal.md`, tests (`logview_test.go`, `logtab_test.go`, `jobpage_log_test.go`, `scannerpage_test.go`, `internal/keymap/keymap_test.go`) and new files in `internal/ui/testdata/`.
