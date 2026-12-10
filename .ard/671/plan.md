# Plan for #671

## Implementation

### Steps
1. `internal/ui/stages.go` (new): data model. `type stageCard struct{ Issue, PR int; Mark rune; State, Title, Role string; Elapsed time.Duration; ETA string; Cost *float64; Progress float64 }` and `type stageCol struct{ Name, Countdown string; Cards []stageCard }`. `func buildStages(s snapshot.Snapshot, now time.Time) [6]stageCol` maps existing snapshot data: Intake·triage from `Snapshot.Open` timeline/`Running` with Stage triage and `Ticks` (loops triage, scanners); Waiting on you from `Snapshot.NeedsYou` and `Snapshot.Queue` (mark `?`, or `!` for blocked via `OpenIssue.Block`); Work and Review from `Snapshot.Running` by `RunningJob.Stage` (progress = Elapsed/MedianDur when `MedianOK`, ETA from `RunningJob.ETA`, cost `LiveCostUSD` via `usd`) plus `Snapshot.Queued` as `~` queued cards; Merge·CI from `PRHolds` and merger-stage jobs; Done from `Issues` whose State ends in done. Countdown per column from the existing `countdown(t TickView, running, paused bool, now)` in `view.go` using `Snapshot.Ticks` (triage/scanners, workers, reviewers, merger, costs). Marks: `!` red, `?` yellow, `~` blue, `●` green, `+` dim; always paired with the mark glyph and word. All titles through `Clean`/`Trunc`.
2. `internal/ui/glyph.go` (new, or extend `view.go` if a helper already exists): `func utf8Locale() bool` reading `LANG`/`LC_ALL`; `glyph(utf, ascii string) string` so `●`→`*`, `▰▱`→`#-`, box lines→ASCII when not UTF-8. Add a `ascii bool` field on `Model` set in `New` so renders stay pure; tests set it directly.
3. `internal/ui/stages_render.go` (new): `func renderStages(m Model, bodyH int) []string`. Layout by `m.width`: >=140 wide (six bordered columns, focused column heavy border, `Events`/jobs panels only if rows remain); 100–139 two-column stack (three stages per row); <100 narrow: stage strip with counts (`You 3 › Triage 0 › [ Work+Review 3 ] ...`) and the focused stage as a list with progress bars and a `Next` box with countdowns. Every row ends through `fit` (Render already applies it; use `ansi.StringWidth` for cell math, never `len`).
4. `internal/ui/model.go`: add `stage, card int` (focused stage 0..5, selected card) fields; clamp in `Update` `snapMsg` branch next to `m.move(0)`. Change the default `view: 3` only if the frame issue says so (leave as is).
5. `internal/ui/view.go`: in `Render`, replace the unconditional `renderBody(m, bodyH)` with a switch: `case m.view == 2: renderStages(m, bodyH)`; default stays `renderBody`. Update footer in `footer()` for view 2 (`h/l stage  j/k card  enter detail`).
6. `internal/ui/keys.go`: in `handleKey` when `m.view == 2`: `h`/`left` and `l`/`right` change `m.stage` (clamped, wrap not needed); `j`/`k` move `m.card` within the focused column instead of `m.move`; `enter` toggles a detail line for the card (issue, state, why, plan hint) without any GitHub effect; keep `o` and `a` working on the selected card's issue by setting `m.selected` to its index in `m.snap.Issues` when present (a only for cards in `Queue`, still via the existing confirm flow). Other views unchanged.
7. `internal/ui/ui_test.go` (+ new `stages_test.go`): see Test plan. Regenerate goldens with the existing `-update` flag, then review diffs.
8. Run `make fmt lint test`.

### Network inputs
None.

### Test plan
Command: `go test ./internal/ui/... ` then `make lint test`.
- `TestStagesGolden` (stages_test.go): view 2, sizes 80x24, 120x40, 160x45, fixtures idle (empty snapshot with ticks) and busy (running worker+reviewer, queued, 3 queue items, a PR hold, a done issue); files `testdata/stages-<WxH>-<idle|busy>.golden`; each also passes `checkFrame` (h rows, w cells).
- `TestStagesBreakpoints`: widths 139/140/99/100 pick the expected layout (wide has six headers; 120 two-col; 80 strip).
- `TestStagesKeys`: `h`/`l` clamp at ends; `j`/`k` clamp within a column; `enter` shows/hides detail; `tab` leaves view 2 and `2` returns with focus kept; keys in other views unchanged (existing `TestKeys` still passes).
- `TestStagesASCII`: `ascii=true` output has no `●▰▱┌` and still carries state words/marks (`!?~*+`).
- `TestStagesHostile`: 500-char CJK/emoji titles via `stress()` keep exact widths at all three sizes; no raw escapes.
- Edge: no ticks (countdown shows `-`), nil cost shows `-`, `MedianOK` false shows ETA `?`, zero cards in every column, 20x8 shows "terminal too small".

### Risk
Low to medium. UI only, read-only, no GitHub effects, no protected paths (nothing under `.github/` or `.ard/`). Shared files `view.go`, `keys.go`, `model.go` are also edited by the sibling view issues (#664 slices), so merge conflicts in `Render` and `handleKey` are likely; keep the switch edits minimal. Mapping snapshot data to six stages is a judgement call where the snapshot has no explicit stage for some items.

### Size
L (roughly 900–1,400 changed lines including goldens). Files: `internal/ui/stages.go`, `stages_render.go`, `glyph.go` (new), `model.go`, `view.go`, `keys.go`, `ui_test.go`, `stages_test.go`, `testdata/stages-*.golden` (new).
