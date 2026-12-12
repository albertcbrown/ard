---
role: engineer
status: done
attempt: 1
---
Adds an `issues` loop that lists open and recently closed issues from GitHub on `intervals.issues` (default 5m, minimum 1m), replaces the issue cache with the result, and adds an `R` key in the command center that wakes it. This round fixes the two review findings.

## Changes
- internal/config: `Intervals.Issues` with default, minimum check and rendering.
- internal/snapshot: `Replace`, `ReplaceClosed`, `Closed` on the issue cache; the config screen now lists `issues` among the intervals.
- internal/servecmd: new `issues.go` loop, registered in `serve.go` and the known-loops list.
- internal/ui: `R` key with pending/timeout handling, toasts, help text and goldens.
- docs/proposal.md: loop, kill-switch exception, config key and `R` documented.
- Tests for each of the above.

## Review findings
- internal/snapshot/config.go:107: fixed: added `{"issues", iv.Issues}` to the config screen intervals; `TestConfigViewFromResolved` now checks the last interval is `issues`.
- internal/servecmd/issues.go:21: fixed: the doc comment now begins with `issuesTicker`.

## Testing
Ran `go test` on `internal/snapshot`, `internal/servecmd` and `internal/ui`; all pass. gofmt reports nothing on the changed packages. I did not run the full `make lint test`.

## Open issues
None.
