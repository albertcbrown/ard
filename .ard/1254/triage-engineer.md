---
role: engineer
status: done
attempt: 1
---
Adds the job log path and a redacted tail of its last five lines to the scanner failure log lines and to the command center's scanner page. The status notice gets only the exit code and the log's file name. The plan has nine steps and tests with a fake scanner. Size M, risk low to medium.

## Open issues
- `scanner.failing` is logged only for runs with outcome `error`, never for `scan_failed`, so a scanner that keeps exiting 1 never reaches it. The plan adds the fields there but does not change what counts as a failure. A maintainer may want to decide whether `scan_failed` should count.
- Files overlap with the plans for #1251 and #1226 (`internal/scanner/pipeline.go`, `internal/servecmd/scannerinfo.go`, `internal/ui/scannerpage.go`). Landing #1251 first would reduce conflicts.
