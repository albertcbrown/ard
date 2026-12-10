---
role: engineer
status: done
attempt: 1
---
Reshapes the `ard serve` issue detail page to show the issue link, labels (`ard:` first), a cleaned, wrapped, scrollable description and the issue's jobs (newest first, with start time, duration and cost). It adds `Body` to the snapshot and fills it from the open-issues cache, so `internal/ui` still does not import `internal/github`.

## Changes
- `internal/snapshot`: `Body` on `CachedIssue` and `OpenIssue`; `StartedAt` and `Duration` on `TimelineEntry`.
- `internal/servecmd/snapshot.go`: `cachingReader` stores a bounded body.
- `internal/ui`: detail page panels (Links, Labels, Description, Jobs), job selection and description scrolling keys, help and footer text, golden frames.
- Tests for snapshot, servecmd and the UI, including untrusted-text cases.

## Testing
`go test ./internal/...` passes. Goldens were regenerated and the help goldens diffed against the pre-change ones. `gofmt -l` only reports a pre-existing unparseable testdata file. I did not run `make lint`.

## Review findings
- `view.go` help text (blocking): fixed. The extra help line is removed and the detail keys are folded into the `esc` line, so the `q  quit (asks)` and glossary lines are back at 80x24 and 120x40.
- `detail.go` narrow layout: fixed. "What you should do" now comes right after "Why ard stopped".
- `detail.go` `detailScrollBy`: fixed. It clamps to `max(n-h, 0)` using the new shared helper `panelRows`, which the render also uses.
- `detail.go` header hint: fixed. Below 100 columns the hint is shortened to "esc back" plus the position, so "(n of m)" is kept.

## Open issues
None.
