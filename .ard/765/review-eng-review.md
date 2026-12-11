---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/hoststat/fsid_unix.go"
    line: 1
    severity: medium
    blocking: false
    message: |
      hoststat does not compile for non-unix targets, though the repo keeps non-unix fallbacks (internal/servecmd/wake_other.go).
      `fsid_unix.go` has no `//go:build unix` line (the `_unix` suffix is not an implicit constraint), and `probe.go` imports `golang.org/x/sys/unix` directly.
      `CGO_ENABLED=0 GOOS=windows go build ./...` fails with `undefined: unix.Statfs_t`.
      Fix: add `//go:build unix` to fsid_unix.go, move the Statfs call into a unix-tagged helper with a fsid=0 stub for other platforms, or state that Windows is unsupported.
  - file: "internal/hoststat/classify_test.go"
    line: 413
    severity: medium
    blocking: false
    message: |
      plan.md's test plan lists hysteresis tests for RAM (87/77) and disk exit thresholds, and disk percent edges ±1 byte on 32 GiB. Only CPU hysteresis is tested.
      The disk and mem exit constants and `down` levels are never checked. Add table cases.
  - file: "internal/hoststat/sampler_test.go"
    line: 829
    severity: low
    blocking: false
    message: |
      TestRollingMean accepts either LevelOK or LevelCrit (`v.CPULevel != LevelOK && v.CPULevel != LevelCrit`), so the level half of the assertion is weak. The fake clock never advances, so the level stays crit after the first 100 sample. Assert the intended level, or advance the clock.
  - file: "internal/servecmd/serve.go"
    line: 11
    severity: low
    blocking: false
    message: |
      The new hoststat import sits in the stdlib group (same in servecmd/snapshot.go and ui/config.go). gofmt accepts it, but the repo groups internal imports separately. Move them to the module group.
  - file: "internal/ui/header.go"
    line: 1447
    severity: low
    blocking: false
    message: |
      The meterSegment doc comment ends mid-sentence ("fixed is true when the segment had to shrink") and mentions a `fixed` result that does not exist. Fix the comment.
---
The change follows plan.md: the hoststat sampler and classifier, the snapshot `Host` field with `disk-low`, the header design with drop orders, drill-in meters, the config Host section, goldens and docs are all present and their tests pass. Findings are non-blocking (a non-unix build break, thinner hysteresis tests than planned, and small comment and import nits).

## Checks
- Lint: `make lint` stops at `go vet` on `internal/roles/testdata/docs/skips/src/_x.go`, a file the change did not touch (a testdata fixture). `gofmt -l` on the changed packages is clean.
- Tests: `go test ./internal/hoststat ./internal/snapshot ./internal/ui ./internal/servecmd` passes.
- Diff coverage: `go test -cover ./internal/hoststat` reports 88.6%. The disk and mem `down` thresholds are only partly exercised (see finding).
- Build: `CGO_ENABLED=0 GOOS=linux go build ./...` is OK. `GOOS=windows` fails in hoststat (see finding). I did not build for darwin cross-target beyond the host test run.
- Fetched files: none; go.sum entries come from the module proxy and checksum database. I did not re-verify the checksums.
