---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/servecmd/serve.go"
    line: 1029
    severity: medium
    blocking: false
    message: |
      The serve wiring has no test: the startup resolve with ARD_TIMEZONE, the re-resolve after the first config load, `logZone` and `warnZoneChange` are never executed by a test.
      Resolve itself is well covered, but the "log once with source" and "restart_required warning on reload" behaviours from plan.md are not. Add a test that calls `warnZoneChange` with a changed config zone and checks one warning, and one that checks the `display.timezone` log line.
  - file: "internal/timefmt/timefmt.go"
    line: 45
    severity: low
    blocking: false
    message: |
      When the system zone is loaded from /etc/localtime, `time.Local.String()` is "Local", so `Zone.Name()` and the startup log show `zone=Local` rather than an IANA name. The UTC-fallback check only matches Go's "UTC" name. Consider logging the abbreviation too, or reading the TZ env var / localtime symlink for a readable name.
  - file: "internal/snapshot/snapshot.go"
    line: 537
    severity: low
    blocking: false
    message: |
      The comment says issues "ended today (UTC)", but the day boundary is now the display zone's midnight (DayFrom). Update the comment.
  - file: "internal/budget/budget.go"
    line: 141
    severity: low
    blocking: false
    message: |
      Comments on `Capped` ("the UTC day start") and `TokenReport` in tokens.go still say UTC after the day moved to the display zone. Reword them.
---
The change follows plan.md and the owner's decisions in the comments (ARD_TIMEZONE, local-midnight budget day). Resolution, formatters, DST day lengths and a UI no-UTC test are covered. The remaining findings are non-blocking: untested serve wiring and stale comments.

## Checks
- Lint: `make lint` ran `go vet ./...`, which stopped at a parse error in `internal/roles/testdata/docs/skips/src/_x.go`. That file is a test fixture the change did not touch. `gofmt -l internal` printed only that same fixture, so the changed files are formatted.
- Tests: `go test -cover` passed for timefmt (70.2%), budget (87.1%), digest, config, ui, snapshot, closeout and roles.
- Diff coverage: the uncovered added lines are in `internal/servecmd/serve.go` (`logZone`, `warnZoneChange` and the resolve wiring) and the `LogReplaceAttrCurrent` unset branch. I did not run `internal/servecmd`, `limits`, `pool`, `reaper` or `cli` tests.
- Remaining UTC use outside the UI is machine-facing (RFC3339 storage, snapshots, workspace stamps), as the issue allows.
