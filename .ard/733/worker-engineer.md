---
role: engineer
status: done
attempt: 1
---
Adds a scanner page to the command center: `enter` on a scanner row in the Next tick box shows its last run, spend over 24h/7d/30d, runs newest first and the issues it tracks. `enter` on a run opens a read-only, scrollable log view. Running runs show a controller-written, unredacted, host-local tail (the owner's decision); finished runs show only logs the controller marked redacted.

## Changes
- `scannerdb`: migration 0003 adds nullable `runs.job_id`; `Run.JobID`; new `Runs(ctx, limit)` (newest first, id tie-break, limit 1..500); schema golden updated.
- `internal/scanner`: `ScanResult.JobID` is set on every return once the job record exists, and the pipeline records it. `redactRunLogs` writes `<log>.redacted` only after a clean replace. New `logtail.go` keeps `<log>.tail` (last 64 KiB, partial first line dropped, 0600, temp file and rename, `ExecDeps.TailEvery`) while the job runs; it is stopped and removed before Cleanup and redaction.
- `state.Store.ScannerJobs`: read-only list of a scanner's jobs.
- `internal/servecmd/scannerinfo.go`: `ui.ScannerSource`. It merges runs with jobs that have no run row (running, limit-stopped), computes rolling spend windows, groups findings by issue (open first, then newest) and resolves the log. Running reads only `.tail`. Finished needs `.redacted` and no `.unredacted`, otherwise withheld or expired. It never opens a raw log. Wired through `runWithUI` by type assertion on the existing jobs source.
- `internal/ui/scannerpage.go` plus model, key, view and help wiring: scanner page, log view, follow mode, periodic refresh while a running log is open, selection keyed by run, and the footer `enter open  n run now` on scanner rows. A finished run never keeps tail content on screen.
- `docs/proposal.md`: documents the `.redacted` marker, the `.tail` exception and the scanner page.

## Testing
`go vet ./...`, gofmt and `go test ./...` all pass. (`make lint test` timed out in my first run, so I ran its parts separately.) Added tests for `Runs`/`job_id`, the `.redacted` marker, the tail writer (window, partial line, mode, removal), pipeline JobID, the servecmd source (spend windows, merge, grouping, every log state, a planted token never returned), and UI behaviour (enter/esc focus, loop-row toast, selection stability, scroll clamp and follow, running to finished, error and >1 MiB, footer) with new goldens. Help goldens updated.

## Open issues
- Plan step 6 (`LastOutcome`/`LastSHA` on `snapshot.ScannerView`) was not done. The page takes them from the source, and the schedule comes from the existing snapshot fields.
- Exec scanners show `n/a (no LLM usage)` when no usage rows exist in 30 days, so an idle agent scanner shows the same.
- No test covers the tail goroutine running inside `runJob`; `startTail` is tested on its own.
- The golden set has no running-on-top or narrow-terminal log variants beyond the 80x24 page.
