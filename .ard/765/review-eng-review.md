---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/ui/testdata/stages-200x60-busy.golden"
    line: 1
    severity: high
    blocking: true
    message: |
      TestStagesGolden/stages-200x60-busy fails at Head: the golden still has the old header.
      The merge of main brought in a stages golden (200x60) that the regeneration of the other goldens did not cover, so it keeps the old frame ("Ard v0.1.2  o/r  [2 Issues]" then "ok  02:34 UTC  today $0.00" is expected now, but the file differs). Run the repo's golden update for internal/ui, check the diff is only the header rows, and commit it. `go test ./internal/ui` must pass.
  - file: "internal/hoststat/fsid_unix.go"
    line: 1
    severity: medium
    blocking: false
    message: |
      Still present: hoststat does not build for non-unix targets. `CGO_ENABLED=0 GOOS=windows go build ./internal/hoststat` fails with `undefined: unix.Statfs_t` (fsid_unix.go has no `//go:build unix`; probe.go:47 uses unix.Statfs directly). Move the Statfs call into a unix-tagged helper with a stub returning fsid 0, or state Windows is unsupported.
  - file: "internal/hoststat/classify_test.go"
    line: 413
    severity: medium
    blocking: false
    message: |
      Still present: only CPU hysteresis is tested. The RAM exit thresholds (87/77) and the disk exit (`down`) thresholds that plan.md lists have no test. Add table cases.
  - file: "internal/hoststat/sampler_test.go"
    line: 56
    severity: low
    blocking: false
    message: |
      Still present: TestRollingMean accepts either LevelOK or LevelCrit for the CPU level. Assert the intended level.
  - file: "internal/ui/header.go"
    line: 147
    severity: low
    blocking: false
    message: |
      Still present: the meterSegment comment ends mid-sentence and mentions a `fixed` result that does not exist.
---
The hoststat and header work still matches plan.md, but `go test ./internal/ui` now fails: the stages-200x60-busy golden, which came in with the merge of main, still has the old header. Regenerate it; the other earlier findings are non-blocking.

## Checks
- Lint: not rerun; the previous round found `make lint` stopping on an untouched testdata fixture.
- Tests: `go test ./internal/hoststat ./internal/snapshot ./internal/servecmd` pass; `./internal/ui` FAILS in TestStagesGolden/stages-200x60-busy.
- Build: `CGO_ENABLED=0 GOOS=windows go build ./internal/hoststat` fails (see finding).
- Diff coverage: not rerun; previous round measured 88.6% for hoststat.
- Fetched files: none; go.sum checksums not re-verified.

## Previous findings
- internal/hoststat/fsid_unix.go: still present
- internal/hoststat/classify_test.go: still present
- internal/hoststat/sampler_test.go: still present
- internal/servecmd/serve.go (import grouping): still present (hoststat still in the first import group)
- internal/ui/header.go: still present
