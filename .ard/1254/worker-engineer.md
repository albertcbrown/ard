---
role: engineer
status: done
attempt: 1
---
A scanner that starts and then exits non-zero now leaves a trail: the controller log names the job log and shows its last redacted lines, the command center's scanner page shows the same, and the status notice adds only the exit code and the log file's base name.

## Changes
- `internal/scanner/logredact.go`: `redactRunLogs` reports whether the main log was cleanly redacted; new `RedactedTail` returns the last N non-empty lines, fail-closed (needs `.redacted`, no `.unredacted`, regular file, at most 1 MiB; control characters stripped, lines cut to 200 runes).
- `store.go`, `engine_job.go`: `ScanError` gains `LogPath` and `Tail`, set after redaction (tail only when redaction was clean). `Error()` is unchanged, so no job text reaches the job record.
- `pipeline.go`, `failing.go`: `scanner.scan_failed` and `scanner.failing` carry `log=` and `tail=` (tail omitted when empty). `RunResult` gains `Exit` and `LogName`.
- `streak.go`: the notice for a plain `scan_failed` run adds "exit N; log `<name>` on the ard host" (base name restricted to `A-Za-z0-9._-`). No job text.
- `internal/servecmd/scannerinfo.go`, `internal/ui/scannerpage.go`: the scanner page shows `Log` and `Tail` lines for the newest `scan_failed`/`timeout` run (text cleaned and truncated).
- `docs/site/operations.md` (Scanner health) and `docs/proposal.md` (scanner failure streaks) updated.

## Testing
`go test ./...` passes. `make lint` runs `go vet` clean; its gofmt step reports a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a file this change does not touch. Added tests: `TestRedactedTail`, `TestScanErrorCarriesLogAndTail` (fake executor, clean and flagged log), `TestStreakNoticeExitAndLog` (asserts no stderr text or directory in the notice), `TestStreakNoticeUnsafeLogName`, `TestTrackFailureLogsTail`, `TestScannerFactsLastFailTail`, and a UI case in `TestScannerPageFailingFacts`. No network.

## Open issues
- `scanner.failing` still fires only for `outcome=error`, so a scanner that keeps exiting 1 never reaches it; the fields are added but what counts as a failure is unchanged, as planned.
- The pipeline test uses the fake engine for the notice and log-line checks; the engine path that fills the tail is covered separately by the fake-executor test, not by a real script.
- Expect merge conflicts with other open plans touching `pipeline.go`, the scanner page and `operations.md`.
