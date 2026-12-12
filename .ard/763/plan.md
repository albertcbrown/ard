# Plan for #763

## Implementation

### Steps

All code is in `internal/ui/` unless noted. Base on main after #742/#759 (both merged); #743 (footer/help text) is not merged, so write the footer text here and let whichever lands second rebase.

1. `stages.go`, constants: reorder to `stYou = iota, stIntake, stWork, stReview, stMerge, stDone, stageCount`. Reorder `stageNames` (`"Waiting on you", "Intake", "Work", "Review", "Merge · CI", "Done · today"`) and `stageShort` (`"You", "Intake", ...`; the narrow strip splits Intake, see step 6). Every use of the constants is by name, so nothing else changes, except `renderStages` medium bands (`i == 4` last band, pairs `0/1`, `2/3`, `4/5`) which stay valid: band 1 becomes You | Intake. Other uses are in `stages_test.go` only (`stYou`, `stWork`, `stDone`, `stIntake`); tests that assume `m.stage` 0 or `left` from 0 must be updated (`stages_test.go:112,140`).
2. `stages.go`, data model: add `Split int` to `stageCol` (new): the number of leading cards in `Cards` that are Scanners cards (only used by `stIntake`). `Cards` stays one list, Scanners cards first and then Triage cards, so `j/k`, `m.card`, `cardIssue`, `selectCardIssue`, `clampStage` and `enter/o/h/H/a` work unchanged and `j/k` crosses the sections as one list.
3. `stages.go`, placement: split `stageOf`'s intake case. New `intakeSection(stage string) (scan bool)`: stages containing `scan` go to Scanners, `triage` to Triage. In `buildStages` insert running and queued cards for `stIntake` in two passes so Scanners cards come first (collect `scanCards`, `triageCards`, then `cols[stIntake].Cards = scan+triage`, `Split = len(scan)`). Queued cards use `queuedStageOf` (never intake today; keep). Add cards for open issues that are not yet claimed: Triage gets an issue with `labels.Pending` in `OpenIssue.Labels` and no running job and no claim label (find the claimed/stage label names in `internal/labels/ard.go`; do not guess), Mark `~`, State `pending`, Worker `-`. Scanners gets an issue carrying `labels.Scanner(name)` (`internal/labels/colors.go:60`) still at intake (pending, unclaimed), Worker = scanner name, so the card shows the scanner name. Skip an issue that already has a running card or sits in `stYou`. Scanner runs (`Issue == 0`) already show `scanner:<name>`; show the bare name in Scanners (adjust `stageLabel` so `stIntake` has no single stage, and `cardRole` yields `scanner:cve` -> keep as is if the golden/doc wording says so; decide: show the scanner name alone in Scanners and `lead`/`engineer` in Triage, both via `cardRole`). Add `stageLabelOf(stage)` if needed.
4. `stages.go`, countdowns: replace `cols[stIntake].Countdown` with two fields `ScanCountdown` (`pick("", "scanners")`) and `TriageCountdown` (`pick("", "triage")`) on `stageCol` (new).
5. `stages.go`, rendering: in `colBox`, when `i == stIntake` (and not narrow) draw two stacked boxes for width `w` and height `h`. New pure `splitHeights(h, nScan, nTriage int) (top, bottom int)`: min 3 rows each (box minimum is 2 so 3 = title+1 line+border); both empty -> 50/50; one empty -> that one collapses to 3 rows (title line, `none`, border) and the other gets `h-3`; otherwise the rest `h-6` is split in proportion to card counts (round, top gets the remainder) on top of the minimum 3 each. If `h < 6` give the top `h/2`. Titles `Scanners (n)` and `Triage (n)`, each with its own countdown as first line, `none` when empty (not `nothing`). The focused section (by `m.card < Split`) is the heavy box; the other is light. Selection index inside the Triage box is `m.card - Split`; reuse `colLines` by passing a sub-slice (refactor `colLines`/`colBox` to take a `[]stageCard`, the selected index (-1 for none), title, countdown). Keep the scroll-to-selected logic per box. Heights must sum exactly to `h` and every row exactly `w` wide (frame invariant).
6. `stages.go`, narrow strip: `narrowStages` builds entries per section: `You n › Scan n › Triage n › Work … › Review › Merge·CI › Done`. The entries map to (stage, section); the selected box under the strip draws only the focused section of Intake (Scanners if `m.card < Split`, else Triage). Use `[ ... ]` for the focused one. Update the hint line. `left/right` in narrow mode: keep moving by column; from Intake `right` leaves the whole column. Simplest rule, keep as in the issue: `←/→` moves between columns, `j/k` crosses sections.
7. `stages.go`, `stageKey`: `n` key: new case. On a Scanners card (`m.card < Split` in `stIntake`) open the existing run-scanner prompt: `m.confirmRunNow = &runNowPrompt{Name: <scanner name>}` as in `runnow.go:44`; the scanner name needs a field `Scanner string` on `stageCard` (new). On a Triage card call `m.runNowCmd("loop", "triage")` and return the cmd; `stageKey` returns `bool`, so handle `n` in `keys.go:~151` before `stageKey` (see `keys.go:173` for the view 1 pattern) and keep it gated on `m.runNow != nil`. Elsewhere in view 2 `n` does nothing.
8. `view.go:205-206`: update the view-2 footer (`n run now` when on an intake card). Update the help text where view 2 is described (search `Intake` / `stage` in `view.go`'s help function). Coordinate wording with #743.
9. `docs/proposal.md:570`: update the view-2 description: column order, Scanners over Triage, the `n` key, the narrow strip, the card worker names. Do not touch other lines.
10. Tests (see Test plan) and regenerate goldens `internal/ui/testdata/stages-*.golden` (80x24, 120x40, 160x45, 200x60 busy and idle) with the repository's existing golden update mechanism (see `goldenFile` in `dashboard_test.go:452` and `TestStagesGolden` in `stages_test.go:52`); review each diff by eye before committing. Other goldens that render view 2 (`dashboard-focus-*`, `ui_test` goldens) may change; check with `go test ./internal/ui/`.

### Network inputs

None.

### Test plan

Command: `make lint test` (or `go test ./internal/ui/ ./internal/snapshot/`). No network.

In `internal/ui/stages_test.go`:
- `TestStageOfIntakeSplit` (table): `scan-cve` -> Scanners, `triage` -> Triage, `worker` -> Work, `review` -> Review, `merge` -> Merge, `unknown` -> Work.
- `TestIntakeCardPlacement`: snapshot with a scanner run, a lead job, a pending unclaimed issue, a scanner-filed pending issue and a claimed pending issue; expect Scanners cards first, `Split` correct, the claimed one absent from Triage, no duplicates.
- `TestSplitHeights` (table): both empty (h=20 -> 10/10); one empty (3 / h-3 and the mirror); uneven (1 vs 3 cards); tiny h (<6); minimum 3 each; sum always equals h.
- `TestIntakeJKCrossesSections`: stage Intake, 2 scanner and 2 triage cards; `j` from card 1 enters Triage (box heavy changes), `k` goes back; clamp at both ends.
- `TestColumnOrder` at widths 80, 120, 160: first box titled `Waiting on you`, second `Intake`/Scanners; narrow strip starts `You n › Scan n › Triage n › Work`.
- `TestRunNowOnIntake`: `n` on a Scanners card sets `confirmRunNow` with the scanner name; on a Triage card returns a cmd for loop `triage`; on a Work card does nothing; nil `runNow` does nothing.
- `TestStagesGolden` regenerated at 80x24, 120x40, 160x45, 200x60 (add a 200x60 idle if missing). Edge cases: empty Intake (both `none`), only scanner cards, long scanner names, ascii mode borders, 18-wide terminal still draws exactly width x height.

### Risk

Medium. No protected paths (`.github/`, `.ard/config.yaml`, scanners, triage, workers, reviewers) and no migrations or security code. The risks are: the constant reorder (all uses are by name, but `m.stage` defaults to 0 and now lands on You), exact width/height invariants of the frame with stacked boxes, selection indices across two boxes, and a golden churn that hides regressions. New card sources (pending issues) rely on label names in `OpenIssue.Labels`, which may lag the controller's real claim state. Single-threaded UI model; no concurrency.

### Size

L (about 600 changed lines including goldens). Files: `internal/ui/stages.go`, `internal/ui/keys.go`, `internal/ui/view.go`, `internal/ui/stages_test.go`, `internal/ui/testdata/stages-*.golden` and possibly other view-2 goldens, `docs/proposal.md`.
