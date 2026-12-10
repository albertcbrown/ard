# Plan for #673

## Implementation

### Steps
1. New `internal/ui/timeline.go`: `renderTimeline(m Model, bodyH int) []string` (new). Pure, clock from `m.snap.TakenAt`. Layout picks by `m.width`: >=140 wide, 100-139 two-column stack, <100 narrow. Each row is built with `fit(row, w)` and external text goes through `Clean`/`Trunc` (`internal/ui/sanitize.go`). Reason: matches the frame's invariants (exact width, no raw text).
2. In `timeline.go`, add a glyph helper `glyphs(lang string)` (new) that returns the diamond, `●`, `▓▒░█`, box and `│` marks, or ASCII fallbacks (`*`, `o`, `#=:.`, `|`) when `LANG`/`LC_ALL` is not UTF-8. Read the env in one place and keep it injectable on `Model` (new field, default from `os.Getenv`) so tests do not depend on the environment. Status marks `! ? ~ ● +` always carry the letter or word too (colour is never the only signal), styled red/yellow/blue/green/dim with lipgloss as in `view.go` styles.
3. Ticks panel ("Next ticks · now → +10 min", narrow: +5 min): one row per loop from `snapshot.Snapshot.Ticks` (`TickView.NextAt`, `Active`, `Backoff`). Place diamonds at the column for `NextAt - TakenAt` and repeat at the loop interval when known (otherwise only the next one). A zero `NextAt` (tick running) shows `running`. Right column: `next in m:ss` via `dur`/`countdown` (`view.go:456`). Housekeeping row (reaper, approvals, costs, budget, digest): show only entries the snapshot has; if no data exists, leave the row out. Title shows the `W: wake all now` hint only; do not add a key handler for `W` in this slice unless one already exists in `keys.go`.
4. Gantt panel ("Running n/max · pods"): rows are pods 1..`Pool.Max`. Ran = `RunningJob.Elapsed` back from now (`▒` projected to `RunningJob.ETA`, `snapshot.ETA` with `Known`), queued = `Snapshot.Queued` (`QueuedETAView.NextTick`, `ETA`) placed in free pods. A `now` line column, axis labels, legend. Window: now-5m..now+15m (wide), shorter in narrow. Leave out the merger and CI rows and the "done" history unless the snapshot already carries them (it has no CI/merge projection); state this in the PR.
5. Horizon panel (now → +8h): `Snapshot.Limits.Windows` (`WindowView.Window`, `Utilization`, `ResetsAt`) gives five_hour/seven_day rows with the reset marker, clamped with an arrow when beyond +8h. Budget row from `Spend.Today.USD` and `Spend.RepoCap`, reset at `Snapshot.DayFrom + 24h`. Paused-work row from `Snapshot.Paused` (`PausedETA.Kind`, `At`), else "none". Digest row: omit (no data source). No data-layer changes.
6. Bottom panels, wide only: Jobs (from `Snapshot.Running` and existing job/spend data) beside "Not workable" (from `Snapshot.Open` and `Block`, `NeedsYou`). Two-column stack: ticks, Gantt, horizon, then a combined list. Narrow: the 80x24 frame as shown, with the `you:` and session cost lines.
7. `j`/`k`/`enter` in `internal/ui/keys.go`: on view 4, `j`/`k` move the Not-workable selection (new `Model` field `tlSel`, clamped like `move` in `keys.go:119`); `enter` toggles an explanation line for the selected item ("why": `OpenIssue.Block.Text`/`Clear`). Other views keep today's behaviour. `esc` closes the explanation. Keep `a`, `o`, `p`, `+`/`-`, `?`, `tab` unchanged.
8. `internal/ui/view.go` `renderBody` (line 260): when `m.view == 4`, return `renderTimeline(m, bodyH)`; other views unchanged. Do not touch the registration of views 1-3 and 5 beyond this branch, to limit conflicts with #670-#672.
9. Goldens `internal/ui/testdata/timeline-{idle,busy}-{80x24,120x40,160x45}.golden`, written by a new test in `internal/ui/timeline_test.go` using the existing `-update` flag, `model()` and `checkFrame` from `ui_test.go`.

### Network inputs
None.

### Test plan
Command: `make test` (`go test ./...`), plus `make lint`; `go test ./internal/ui -update` once to write goldens, then review them.
- `TestTimelineGolden`: idle and busy fixtures x 80x24, 120x40, 160x45; expect exact golden, and `checkFrame` (rows = h, each w cells).
- `TestTimelineBreakpoints`: widths 99, 100, 139, 140 select narrow, stack, stack, wide (assert a distinguishing string per layout).
- `TestTimelineASCIIFallback`: `LANG=C` gives output with no non-ASCII runes from the glyph set; UTF-8 gives diamonds.
- `TestTimelineKeys`: on view 4, `j`/`k` clamp at both ends; `enter` opens and `enter`/`esc` closes the why line; the same keys on view 3 are unchanged.
- `TestTimelineStatusMarksNotColourOnly`: stripped output of each state contains the mark and its word.
- Edge: zero `NextAt`, empty snapshot (no `Windows`, `Paused`), `ResetsAt` beyond +8h, hostile 500-char CJK titles (use `stress`), `Pool.Max` 0 and 16, terminal 20x8 (too-small path).
- Failure: `Elapsed` larger than the window and negative durations do not panic or overflow a row.

### Risk
Low to medium. UI only, read-only, no protected paths (`.github/`, `.ard/config.yaml`, scanners, triage, workers, reviewers) and no data, interface or migration changes. Main risks are merge conflicts in `view.go`/`keys.go`/`ui_test.go` with the parallel view issues (#670-#672) and wide-glyph width errors, covered by the `checkFrame` assertions.

### Size
L (roughly 700-1000 changed lines, goldens included). Files: `internal/ui/timeline.go` (new), `internal/ui/timeline_test.go` (new), `internal/ui/view.go`, `internal/ui/keys.go`, `internal/ui/model.go`, `internal/ui/testdata/timeline-*.golden` (6 new).
