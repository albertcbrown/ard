---
role: engineer
status: done
attempt: 1
---
Kept the existing plan after re-checking it against current main; every symbol it names still exists. It adds the job log path and a redacted tail of the last five lines to the scanner failure log lines and the command center's scanner page, and gives the status notice only the exit code and the log's file name. Size M, risk low to medium.

## Open issues
- `scanner.failing` is logged only for runs with outcome `error`, never for `scan_failed`, so a scanner that keeps exiting 1 never reaches it. The plan adds the fields there but does not change what counts as a failure. A maintainer may want to decide whether `scan_failed` should count.
- Several other open plans (#1251, #1269, #1259, #1262) touch `internal/scanner/pipeline.go`, `internal/ui/scannerpage.go` or `docs/site/operations.md`, so expect merge conflicts.
