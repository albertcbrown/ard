---
role: engineer
status: done
attempt: 1
---
Adds one shared log viewport (`internal/ui/logview.go`) for the view 3 Log tab, the job page file view and the scanner page run log, replacing the three follow implementations. It adds an explicit autoscroll flag on `s`, a position anchored to entry sequence numbers, `g`/`G`/`home`/`end` and arrow scrolling on all three views, a rendered-line cache and the `Autoscroll:On  FullScreen:Off  Wrap:Off` indicator.

## Changes
- `internal/keymap/keymap.go`, `docs/site/configuration.md`: new `log` scroll scope with `autoscroll`, `scroll_top`, `scroll_bottom`, `scroll_up`, `scroll_down`, `scroll_page_up`, `scroll_page_down`. `follow` and `raw_log` stay as they were.
- `internal/ui/logview.go` (new): viewport (autoscroll flag, anchor by sequence plus line offset, clamps when the anchored entry is trimmed), indicator, marker row, line cache.
- `logtab.go`, `jobpage.go`, `scannerpage.go`, `model.go`: entries carry a `Seq`; lines carry sequence numbers; scanner tail replacement renumbers by overlap so the anchor survives; the three views resolve log keys through the `log` scope first. Scrolling to the bottom no longer resumes autoscroll; `s` or `G`/`end` do. `j`/`k` still scroll the job page file.
- Footers, in-pane hints, help text (`view.go`, `masterdetail.go`, `help.go`) and `docs/proposal.md` updated. Marker text no longer says following/paused, since the indicator shows it.
- Tests: new `logview_test.go` (viewport, anchoring across trim, cache hit and miss, tail replacement numbering, indicator), scanner and job page key tests; existing tests and goldens updated.

## Testing
`go test ./...` passes and `go vet ./...` is clean. gofmt is clean on the changed files. Goldens were regenerated with `-update` and the diffs reviewed.

## Open issues
- The new `log` key map screen name is user-visible config; maintainers may want to confirm it.
- The job page footer for a log no longer lists `G follow` to stay within 80 columns; help lists it.
- On non-growing job files `s` does nothing and the indicator shows Autoscroll:Off.
- Goldens for the indicator exist at the sizes the existing suites use (view 3 at 120 and 160, job and scanner pages at 80 and 120), not a dedicated off-state set.
