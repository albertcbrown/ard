---
role: engineer
status: done
attempt: 1
---
On the stage-columns view (view 2), `enter` on an issue card now opens the issue detail page, and `esc` returns to the card of the issue the detail last showed, even if snapshots reordered cards or moved the issue to another stage. The inline why line moved to `w`.

## Changes
- `internal/ui/stages.go`: `enter` opens the detail for cards with an issue and does nothing otherwise; `w` toggles the why line; new `selectCardIssue` searches the current stage, then all stages, and clamps if the issue is gone; column hint is now `a approve · enter open`.
- `internal/ui/detail.go`: `closeDetail` calls `selectCardIssue(m.detailIssue)` in view 2. `detailIssue` is used instead of a new `back.issue` field, so `j`/`k` moves are followed.
- `internal/ui/view.go`: view-2 footer shows `enter: nothing to open` on cards with no issue, else `enter detail  w why`.
- `internal/ui/stages_test.go`, `testdata/stages-*.golden`: new and updated tests, regenerated goldens (hint and footer text only).
- `docs/proposal.md`: keys paragraph describes the new view-2 behaviour.

## Testing
`go test ./internal/ui` passes, including new tests: six-column enter table, `w` toggle, esc after reorder, after stage move, after `j` blocked jump, issue gone, and job-page round trip (the job page is simulated by setting `jobPage`). `make lint test` timed out in my sandbox while downloading modules, so the full suite and linter were not run; only `go vet`/`gofmt` on `internal/ui` were clean.

## Open issues
- The owner still needs to confirm that the why line stays on `w`; `w` is not bound elsewhere in `keys.go`.
- Full `make lint test` should be run by CI.
