---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/ui/testdata/dashboard-idle-200x60.golden"
    severity: high
    blocking: true
    message: |
      The 200x60 dashboard goldens were not regenerated, so `go test ./internal/ui` fails (TestDashboardGolden/dashboard-idle-200x60 and dashboard-busy-200x60).
      They still show the old two-row header (`ard serve  o/r ...`, `ok  2026-12-09 02:28:04Z ... limits five_hour ...`); the new header renders `Ard v0.1.2  o/r ...` and `ok  02:28 UTC ...`. dashboard_test.go:77 includes the 200x60 size, but the patch only touches the 80, 120 and 160 dashboard goldens.
      Regenerate dashboard-idle-200x60.golden and dashboard-busy-200x60.golden with the repository's golden update flow, check that the header meters and sparklines look right at 200 columns, and rerun `go test ./internal/ui`.
  - file: "internal/hoststat/classify_test.go"
    line: 415
    severity: medium
    blocking: false
    message: |
      Still present from the previous round: only CPU hysteresis is tested. The RAM exit thresholds (87/77) and the disk `down` thresholds have no test.
      Add table cases for MemLevels and DiskLevels `down` values and a tracker run on them.
  - file: "internal/ui/header.go"
    line: 147
    severity: low
    blocking: false
    message: |
      Still present: the meterSegment doc comment does not say what it returns when no form fits (an empty string).
---
The change matches plan.md, but `go test ./internal/ui` fails at the Head commit because two 200x60 dashboard goldens are stale, so this needs changes. The previous round's non-blocking test gap is still open.

## Checks
- Lint: `make lint` printed only module-download lines and a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a file the change does not touch. No findings on the changed files; the run did not complete cleanly.
- Tests: `go test ./internal/hoststat` passes. `./internal/snapshot` and `./internal/servecmd` pass. `./internal/ui` FAILS in TestDashboardGolden for the 200x60 idle and busy goldens.
- Diff coverage: not rerun this round; the previous round measured 88.6% for hoststat.
- Fetched files: none beyond the go.mod and go.sum additions. Checksums were not re-verified.

## Previous findings
- internal/hoststat/classify_test.go: still present (RAM and disk exit thresholds untested)
- internal/ui/header.go: still present (doc comment, low)
- internal/ui/testdata/stages-200x60-busy.golden: resolved earlier; a different 200x60 golden failure is now reported above
- internal/hoststat/fsid_unix.go: resolved
- internal/hoststat/sampler_test.go: resolved
