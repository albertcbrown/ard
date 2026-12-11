---
role: engineer
status: done
attempt: 1
---
Adds a read-only `issues` controller loop that lists open issues (and recent closed ones) and replaces the issue cache, plus an `R` key on views 1 and 2 that wakes it through run-now and toasts progress, result and failure. A new `intervals.issues` config key sets its schedule (default 5m, minimum 1m).

## Changes
- internal/config: `intervals.issues` (default 5m, 1m minimum), shown in config check and the config screen.
- internal/snapshot/issues.go: `Replace`, `ReplaceClosed`, `Closed`.
- internal/servecmd: new `issues` loop (no claims, not kill-switch gated, reads only), registered and accepted by run-now and `--loops`.
- internal/ui: `R` key on views 1 and 2 with pending state, repeat-press guard, 2-minute timeout, done and failure toasts; help text.
- docs/proposal.md: loop list, kill-switch exceptions, config, `R` key, cache wording.
- Tests and goldens for all of the above.

## Testing
`go test ./internal/...` passes for the packages touched; goldens regenerated for the footer change. `make lint` reports only a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a testdata file this change does not touch.

## Review findings
- internal/ui/view.go:207 (blocking): fixed. The `R reload issues` hint is now added to the footer only in views 1 and 2; views 3, 4 and 5 no longer show it. Goldens updated.
- internal/ui/reload.go:825: fixed. A tick completes the pending reload only if it started after the press (`Start.After(At)`). Added `TestReloadIgnoresTickStartedBeforePress`; the test helper now sets `Start`.
- internal/servecmd/issues.go:323: not changed. The reviewer calls it minor and self-correcting; the next tick restores any dropped issue.

## Open issues
None.
