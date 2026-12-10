---
role: engineer
status: done
attempt: 1
---
Adds a full-screen issue drill-in to the `ard serve` UI. `enter` on a selected issue in any view opens it, and `esc` restores the previous view and selection. It is drawn from the snapshot only, with no GitHub call.

## Changes
- `internal/ui/detail.go` (new): `renderDetail` draws Why ard stopped, What ard said, What you should do (steps, next worker tick, ETA), Labels, Timeline, Jobs & cost (lifetime and session cost, `-` when unknown) and Links. It uses two columns at width 120 or more, and one stacked column below that, where lower-priority panels are cut with `…`. Also `openDetail`/`closeDetail`, the single hook for the views, and next/previous blocked issue.
- `internal/ui/model.go`: new `detail`, `detailIssue` and `back` fields; `focusDetail` is removed.
- `internal/ui/keys.go`: in the detail, `esc`, `o` (opens the issue), `j`/`k`, `?` and `q` work. View keys, `R`, `U` and `a` do nothing. Outside it, `enter` calls `openDetail`.
- `internal/ui/view.go`: `Render` branches to the detail; it has its own footer without `R`/`U`; help text updated.
- `internal/ui/masterdetail.go`: removes the old narrow-only detail focus, which the new detail replaces.
- Tests and goldens: `detail_test.go` and 12 `detail-*` goldens at 80x24 and 160x45 for the six fixtures; the three help goldens and one existing master-detail test were updated for the changed `enter` behaviour.

## Testing
`go test ./...` passes (goldens written with `-update`, then rerun). `go vet ./internal/ui` is clean. New tests: goldens, esc restore, enter with no issue, sanitising of escape/OSC/bidi/C1 text, R/U inert, `o` and `j`/`k`, issue no longer open, nil costs, terminal too small. `make lint` did not finish here: `gofmt` reports a parse error in the existing `internal/roles/testdata/docs/skips/src/_x.go`, which I did not touch.

## Open issues
- The snapshot has no comment text, so "What ard said" is built from the close-out and the blocking reason, as the plan says. It is not the real last comment.
- The snapshot does not link a PR to an issue (`PRHold.PR` carries no issue number), so no PR link is shown. `o` opens the issue; the plan link is shown but not openable. The timeline has no timestamps in the snapshot, so it shows jobs without times.
- The "Then" line uses the `worker` loop's tick and the first known queued ETA, which is approximate.
