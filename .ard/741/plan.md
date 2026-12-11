# Plan for #741

## Implementation

### Steps
1. `internal/ui/model.go` (line 58): extend `back` to `struct{ view, selected, issue int }` (new field `issue`). Reason: remember the issue, not just an index.
2. `internal/ui/detail.go` `openDetail(n)`: also set `m.back.issue = n`. `closeDetail()`: after restoring view/selected, when `m.view == 2` call new `m.selectCardIssue(m.detailIssue)` (the issue the detail showed last, so `j`/`k` moves are followed). Do not change the view-1 `popDash` path.
3. `internal/ui/stages.go`: add `func (m *Model) selectCardIssue(n int)`: build `cols := buildStages(m.snap)`; search `cols[m.stage]` first, then every stage in order, for a card with `Issue == n`; on a hit set `m.stage`, `m.card`, `m.cardWhy=false`; if not found keep `m.stage` and call `m.clampStage(cols)`. Reason: selection follows reordering or stage changes (new).
4. `stages.go` `stageKey`: change `case "enter"` to `if n := m.cardIssue(); n > 0 { m.openDetail(n) }; return true` (no-op for PR/queued cards, no `clampStage` needed). Add `case "w": m.cardWhy = !m.cardWhy` to keep the inline why line (owner decision pending, settled in #743; flag in PR).
5. `stages.go:109`: column hint `a approve · enter why` -> `a approve · enter open`; add `w why` only if it fits the 80-col layout.
6. `internal/ui/view.go` (~line 224, the view-2 footer): keep `enter detail`; when `m.cardIssue() == 0` use `enter: nothing to open` instead, mirroring the view-1 pattern at `view.go:176-178`. Mention `w why` if width allows. Keep the `HasPrefix` guard.
7. `internal/ui/stages_test.go`: update tests (see Test plan); regenerate goldens with `go test ./internal/ui -run TestStagesGolden -update`, then inspect the diff (only hint/footer text should change).
8. `docs/proposal.md`: in the command-center view-2 text (the view-2 (Issues) bullet if #740 landed; otherwise the keys paragraph near line 569, "Keys:" list) add: "`enter` opens the issue detail; `esc` returns to the same card; `w` toggles the inline why line". Run `make lint test`.

### Network inputs
None.

### Test plan
Command: `make lint test` (focused: `go test ./internal/ui`).
- `TestStagesEnterOpensDetail` (table over the six columns, `busyStages()`, `internal/ui/stages_test.go`): select stage, card 0, `enter`; expect `m.detail` true and `m.detailIssue == cardIssue()`. PR-hold and queued-slot cards (`cardIssue()==0`): `m.detail` stays false.
- `TestStagesKeys` (replace lines 121-128): `enter` does not show `why:` and opens detail (esc back); `w` shows `why:`, second `w` hides.
- `TestStagesEscSameCard`: `stYou`, card 1 (#660), `enter`, deliver `snapMsg` that places #660 at index 0, `esc`; expect `stYou`, card 0, `cardIssue()==660`.
- Stage move: snapshot moves the issue to another stage while the detail is open; `esc` selects it there.
- `j` in the detail moves to another blocked issue; `esc` selects that issue's card.
- Issue vanished: `esc` keeps the stage and clamps `card`.
- Job page round trip: detail -> `enter` job -> `esc` -> detail -> `esc` -> view 2 with the same issue selected.
- Footer: with a no-issue card focused, `Render` contains `enter: nothing to open`.
- Goldens `testdata/stages-*.golden` regenerated.

### Risk
Low. UI-only, no protected paths (`.github/`, `.ard/config.yaml`, role dirs) touched, no migrations, no concurrency beyond the existing Bubble Tea update loop. A key-binding change is user-visible (`enter` no longer toggles why). Keeping `why` on `w` needs owner confirmation; check that `w` is not bound globally.

### Size
S to M (about 150 changed lines including tests and goldens). Files: `internal/ui/model.go`, `detail.go`, `stages.go`, `view.go`, `stages_test.go`, `internal/ui/testdata/stages-*.golden`, `docs/proposal.md`.
