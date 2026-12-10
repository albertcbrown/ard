---
role: engineer
status: done
attempt: 1
---
Adds view 5, the calm view, to the `ard serve` UI: a status sentence, one "Do next" card for the oldest block, short waiting lists, and one-line ticks and session cost, with wide (>=140), two-column (100-139) and narrow (<100) layouts and an ASCII glyph fallback.

## Changes
- `internal/ui/calm.go` (new): `renderCalm` and helpers (`calmStatus`, `oldestBlock`, `calmCard`, lists, slots, cost); colour marks `!` red, `?` yellow, `~` blue, `●` green, always with the character; every row goes through `fit` and outside strings through `Clean`/`Trunc`.
- `internal/ui/model.go`: `calmSel`, `calmOpen`, `ascii` fields; `ascii` is set once in `New` from `LC_ALL`/`LC_CTYPE`/`LANG`; selection is clamped on each snapshot.
- `internal/ui/keys.go`: `selectedIssue()` so `a` and `o` act on the card's item in view 5; `j`/`k` walk the calm items there; `enter` expands the card, `esc` collapses.
- `internal/ui/view.go`: dispatch to `renderCalm` for view 5; two help lines.
- Tests: `calm_test.go` and six new `testdata/calm-*.golden`; the three `*-help.golden` files changed for the new help lines.

## Testing
`go test ./internal/ui` and gofmt/go vet on the package pass. Added goldens (idle and busy at 80x24, 120x40, 160x45) with frame size checks, oldest-block, keys, breakpoints (139/140, 99/100), ASCII, and edge/hostile-text tests.

## Open issues
- `NeedsYou` is ordered by code, not age, so "oldest" is the lowest issue number (commented in code). The snapshot has no block age, so the card has no "blocked 30m" text.
- Not drawn because no data exists yet: done (`+`) rows, housekeeping tick line, per-issue session costs. `R` re-run is omitted as it is not implemented.
- `make lint` was not run to completion here (the toolchain download stalled and `go vet ./...` hit an unrelated testdata file); the wider test run timed out.
- Views 1-4 may conflict on the `Model.ascii` field and `Render` dispatch; the frame header still names view 5 "Dashboard" (frame code, unchanged).
