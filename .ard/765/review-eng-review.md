---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/hoststat/sampler.go"
    line: 82
    severity: medium
    blocking: false
    message: |
      Sampler.Run still has no test; the ticker cadence and the every-fifth-tick disk sampling are unexercised.
      Add a test that runs Run with a fake probe under a short context, checks that CPU/mem and disk were sampled, and that Run returns on cancel. This may need an injectable interval.
  - file: "internal/servecmd/serve.go"
    line: 11
    severity: low
    blocking: false
    message: |
      The hoststat import still sits in the standard-library import group. Move it to the module-import group.
  - file: "internal/hoststat/sampler.go"
    line: 154
    severity: low
    blocking: false
    message: |
      When one watched path fails its probe but another succeeds, the failed volume silently drops from the view and the stale marker never shows, because diskAt is refreshed. Consider keeping the last reading with LevelUnknown for the failed path.
---
The latest round is a merge of main into the branch. The code is unchanged from the approved round: it builds, the tests pass and I found no blocking problem. The previous non-blocking findings are still present.

## Checks
- Lint: `make lint` fails only on `internal/roles/testdata/docs/skips/src/_x.go`, a deliberately unparsable fixture that this change did not touch. `gofmt -l internal` lists nothing else.
- Tests: `go build ./...` passes. `go test` passes on hoststat, snapshot, ui and servecmd.
- Diff coverage: not re-run; the code is unchanged since the last round, where `Sampler.Run` and part of the host source wiring were uncovered.
- Checksums: go.sum hashes were not re-verified; `go build` accepted them. No fetched files other than Go modules.

## Previous findings
- internal/hoststat/sampler.go (Run untested): still present
- internal/servecmd/serve.go (import grouping): still present
- internal/hoststat/sampler.go (failed volume drops silently): still present
