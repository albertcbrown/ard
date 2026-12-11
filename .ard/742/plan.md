# Plan for #742

## Implementation

### Steps

1. `internal/ui/stages.go`, `stageCard` and `buildStages`: add `Worker string` (new, bare role) and `Cost *float64` filled for every card. Fill `Worker` from `r.Role` (running), `q.Role` (queue and `s.Queued`), and for Done, waiting, blocked and PR-hold cards from the last entry of `OpenIssue.Timeline` (Done cards: the role from `x.State`, as `Role` is now). Build `costByIssue` from `s.Issues` (`CostUSD`, same source as `costOf`, `dashboard.go:258`), falling back to the running job's `LiveCostUSD`; set `Cost` on waiting and blocked cards too. Keep `Role`, `ETA`, `Progress`, `Elapsed` fields only if still used (remove dead ones; `bar` goes if unused). Reason: data for the new row; build still passes because `cardLines` still reads the old fields until step 3.
2. `internal/ui/stages.go`, new pure code: `type fieldWidths struct{ref, worker, status, cost int}`, `func colWidths(cards []stageCard) fieldWidths` (widest value per field, caps 8/12/14/7, worker and cost minimum 1 for `-`, ref via `cardRef` but `queue` for queued slot cards), and `func cardRows(c stageCard, fw fieldWidths, W int, sel bool, ...) []string` returning the card rows without the blank separator. Bands from the column's own widths: meta1 = 4+ref+2+worker+2+status+2+cost; 1 line if W >= meta1+2+10; 2 lines if W >= meta1; 3 lines if W >= 4+ref+2+status+2+cost (cost right-aligned to W with `joinEnds`); else 4 lines. Cells cut with `Trunc` (`…`) at caps; in 3/4-line modes line 1 cuts `status` first so `#n` always shows. Title goes through `Clean` and `Trunc` on its own line (last field in 1-line mode); nothing wraps. The mark uses `m.glyphMark`, so `cardRows` is a Model method or takes the rendered mark as an argument (decide for testability; prefer passing the mark string).
3. `internal/ui/stages.go`, `cardLines` and `colLines`: `cardLines(c, fw, w, sel, detail)` calls `cardRows`, in 1-line mode renders the row with `selStyle` (as `dashboard.go:296-298`: `selStyle.Render(ansi.Strip(line))`), keeps the `> ` cursor in every band, and appends the `why:` row cut to W when `sel && detail`. `colLines` computes `colWidths` once per column, and appends the blank separator only when the band has 2 or more lines. Check `colBox`'s scroll logic (looks for a `> ` prefix) still finds the selected row in every band.
4. Progress bar and ETA: drop them from cards (the issue's default; the Dashboard Running box and the detail page keep them). Owner to confirm at plan approval; the alternative is a dim `0m39s ETA ~02:43Z` row for running cards in the 2 to 4 line bands.
5. `internal/ui/stages_test.go`: add the tests below, extend `TestStagesGolden` size list with `{200, 60}` for busy only (add `stages-200x60-busy`), then regenerate with `go test ./internal/ui -update` and review the diff of `internal/ui/testdata/stages-*.golden`.
6. `docs/proposal.md`: update the view-2 bullet in the Command center paragraph (Observability section; the #740 rename may or may not have landed, so edit whichever name is present): row format `#n worker status cost` then title, the four bands with the worst-case thresholds (63, 49, 29), ETA and progress live on the Dashboard and the detail page, cost shown for waiting and blocked cards.

### Network inputs

None.

### Test plan

Command: `make lint test` (also `go test ./internal/ui`).

- `TestCardRows` (table, `stages_test.go`): W = 20, 28, 29, 48, 49, 62, 63, 77, 120, checking the line count and each line's text after `ansi.Strip`. Cases: long title cut with `…` only on the title line; 6-digit issue number; `PR#12345`; worker empty shows `-`; cost nil shows `-`; 20-character status cut at 14; title with control characters and escape sequences (no raw ESC in output); every row has width at most W.
- `TestCardAlignment`: three cards in one column with different role lengths; status and cost start at the same offsets in 1-line and 2-line bands; cost right-aligned.
- `TestCardSelection`: `>` appears on the selected card's first row in every band; `selStyle` escape appears only in the 1-line band (use a color profile that emits it, or compare against `selStyle.Render`).
- `TestStagesBreakpoints`: add per-size band assertions: 80x24 gives 1-line cards, 120x40 gives 2, 160x45 gives 4, 200x60 gives 3 (count rows per card in the busy fixture).
- `TestCardCost`: waiting (approval queue) and blocked cards show cost when `s.Issues` has spend; none otherwise `-`.
- Existing `TestStagesKeys` (selected card scroll, enter shows `why:`) must still pass.
- Goldens: `stages-{80x24,120x40,160x45}-{busy,idle}` regenerated, new `stages-200x60-busy`; `checkFrame` guarantees exact frame size.
- Edge cases: empty column (still `nothing`), W very small (below 4+ref), ASCII mode (`m.ascii`).

### Risk

Low. TUI rendering only, read-only. No protected path (`.github/`, `.ard/config.yaml`, `.ard/scanners/`, ...) is touched, no public interface or migration. Merge conflicts with #741 (touches `cardLines` for `why`) are likely but small. Frame width/height invariants (`fit`, `checkFrame`) must hold; the `Clean` call on every field keeps hostile text safe.

### Size

M to L (roughly 250 to 400 changed lines excluding goldens). Files: `internal/ui/stages.go`, `internal/ui/stages_test.go`, `internal/ui/testdata/stages-*.golden` (6 changed, 1 new), `docs/proposal.md`.
