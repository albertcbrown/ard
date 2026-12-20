# Plan for #1254

## Implementation

### Steps

1. `internal/scanner/logredact.go`: make `redactRunLogs` return `cleanLog bool`, true only when `h.LogPath` was redacted and its `.redacted` marker was written (no `.unredacted` marker). Update the one caller. Add new `func RedactedTail(logPath string, n int) (lines []string, ok bool)`: returns false unless `logPath+RedactedSuffix` exists, `logPath+UnredactedSuffix` does not, and the log is a regular file of at most 1 MiB. Otherwise it returns the last `n` non-empty lines, each cut to 200 runes with control characters stripped (reuse `FirstLine`'s mapping). Servecmd reuses this, so the fail-closed rule lives in one place.
2. `internal/scanner/store.go`: add `LogPath string` and `Tail []string` to `ScanError`. `Error()` and `Unwrap` stay unchanged, so the tail never reaches the job record, `last_error` or the status notice.
3. `internal/scanner/engine_job.go`: in the deferred `redactRunLogs` func in `runJob` (it runs after Cleanup, once the process has stopped), if `errors.As(err, &se)`, set `se.LogPath = h.LogPath`. When redaction was clean, also set `se.Tail, _ = RedactedTail(h.LogPath, 5)`. The `err` result is already named, so the same pointer reaches the pipeline. Guard against `h.LogPath == ""`.
4. `internal/scanner/pipeline.go` (~line 315): the `scanner.scan_failed` line adds `"log", se.LogPath` and `"tail", strings.Join(se.Tail, " | ")`. It omits `tail` when `se.Tail` is empty. Set new `RunResult.Exit int` and `RunResult.LogName string` (`filepath.Base(se.LogPath)`; `Exit` is `se.Exit`, and `LogName` is empty when the run timed out). Add both fields to `RunResult`.
5. `internal/scanner/streak.go`: change `streakNotice(scanner, class string)` to also take `res RunResult`. For `class == "scan_failed"` and `res.LogName != ""`, append ``exit N; log `<name>` on the ard host``. Allow only `[A-Za-z0-9._-]` in the base name (new helper like `sanitiseClass`); otherwise drop the log part. Guard-rule classes keep today's text. No job text is added. Update the `noteRun` call.
6. `internal/scanner/failing.go`: `scanner.failing` fires only for `outcome=error`, never for `scan_failed`. In `trackFailure`, when `runErr` holds a `*ScanError` (`errors.As`), add the same `log=` and `tail=` fields to the `scanner.failing` line. Do not change what counts as a failure. See Risk.
7. `internal/ui/scannerpage.go`: add `LastFailLog string` and `LastFailTail []string` to `ScannerFacts`. In `scannerFactLines`, when set, add a `Log` line with the base name, then up to 5 `Tail` lines, each passed through `Clean` and `Trunc` (the page already treats strings as untrusted).
8. `internal/servecmd/scannerinfo.go` (`Scanner`): find the newest run with outcome `scan_failed` or `timeout`. Load its job with `s.store.Job`, and unmarshal `Handle` as `RunLog` does. Fill `f.LastFailLog = filepath.Base(h.LogPath)` and `f.LastFailTail` from `scanner.RedactedTail(h.LogPath, 5)`. Skip the tail for a running job or a missing handle. A missing log, a flagged log or a log with no `.redacted` marker gives no tail. Keep an existing job-load error non-fatal for this part.
9. Docs: `docs/site/operations.md` ("Scanner health": the `log=` and `tail=` fields and their redaction rule, the notice text, the scanner page lines). `docs/proposal.md` Observability, scanner failure streaks: the notice now adds the exit code and the log file's base name, and still carries no log text. Optionally add a line to `docs/site/command-center.md` for the scanner page.

### Network inputs
None.

### Test plan
Run `make lint test`. No network; use a fake scanner script and the fake executor already in `internal/scanner/harness_test.go`.
- `TestScanFailedLogsTail` (`internal/scanner/pipeline_test.go`): the fake scanner writes 7 lines to stderr, one of them blank, and exits 1. The log has `scanner.scan_failed` with `log=` set and `tail=` holding only the last 5 non-empty lines.
- `TestScanFailedFlaggedNoTail`: the log redactor flags the log (so `.unredacted` exists), or fails. Expect `log=` present and no `tail` attribute, and none of the log text anywhere in the captured logs.
- `TestRedactedTail` (`internal/scanner/logredact_test.go`): table with no marker, both markers, redacted only, fewer than 5 lines, a blank-only log, an oversize log, a symlink, and a long line (cut to 200 runes).
- `TestStreakNoticeExitAndLog` (`internal/scanner/pipeline_streak_test.go`): stderr holds a distinctive string. The posted comment contains `exit 1` and the log's base name, and does not contain the stderr text or the directory path. A timeout run has no exit text. A guard-rule class keeps its old text.
- `TestTrackFailureLogsTail`: `scanner.failing` carries `log=` and `tail=` when the error chain holds a `*ScanError` with a tail, and neither otherwise.
- `TestScannerFactsLastFailTail` (`internal/servecmd`, near the existing scanner info tests): the last failed run with a redacted log gives the tail. A flagged, unredacted or missing log gives no tail. A later `ok` run still shows the last failed run's tail.
- UI test (`internal/ui/scanner_layout_test.go`): the facts show a `Log` line and the tail lines, with escape sequences stripped, within the width.
- Existing tests that assert `streakNotice` text or the `RunResult` literal must be updated.

### Risk
Low to medium. No protected paths, migrations or concurrency changes. The security-sensitive part is showing job text: `tail` is read only after redaction succeeded and no `.unredacted` marker exists, and never goes to GitHub (the status notice carries only the exit code and a sanitised base name). The tests assert both. `scanner.failing` fires only for `outcome=error` runs, not `scan_failed`, so a scanner that keeps exiting 1 never gets that line; this plan leaves the counting alone. `internal/scanner/pipeline.go`, `internal/servecmd/snapshot.go`/`scannerinfo.go` and `internal/ui/scannerpage.go` are also in the plans for #1251 and #1226, so expect merge conflicts.

### Size
M (about 250 changed lines including tests and docs). Files: internal/scanner/logredact.go, store.go, engine_job.go, pipeline.go, streak.go, failing.go, their tests (`logredact_test.go`, `pipeline_test.go`, `pipeline_streak_test.go`, `failing_test.go`), internal/servecmd/scannerinfo.go and its test, internal/ui/scannerpage.go and `scanner_layout_test.go`, docs/site/operations.md, docs/proposal.md.
