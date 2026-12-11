---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/hoststat/sampler.go"
    line: 88
    severity: medium
    blocking: false
    message: |
      Sampler.Run has no test (0% coverage); the ticker cadence and the every-fifth-tick disk sampling are unexercised.
      Add a test that runs Run with a fake probe under a short context and checks that CPU/mem and disk were sampled and that Run returns on cancel. The tick interval is a constant, so this may need an injectable interval.
  - file: "internal/servecmd/serve.go"
    line: 11
    severity: low
    blocking: false
    message: |
      The hoststat import sits in the standard-library import group. gofmt accepts it, but it breaks the repository's grouping; move it to the module-import group.
  - file: "internal/hoststat/sampler.go"
    line: 182
    severity: low
    blocking: false
    message: |
      When one watched path fails its probe but another succeeds, the failed volume silently drops from the view, and the stale marker never shows because diskAt is refreshed. Consider keeping the last reading with LevelUnknown for the failed path. The failure is logged once, so this is minor.
---
The change follows plan.md: the hoststat package, the snapshot wiring (`disk-low` on red disk, meters hidden under k8s), the Design B header, the drill-in meters, the config Host section, the goldens and the docs. I found no blocking problem.

## Checks
- Lint: `make lint` fails only on `internal/roles/testdata/docs/skips/src/_x.go` (a deliberately unparsable fixture that this change did not touch). It reported nothing on the changed files.
- Tests: `go test -race` with coverage on hoststat, snapshot, ui and servecmd all pass (88%, 93%, 92%, 81%).
- Diff coverage: uncovered added code is `Sampler.Run`, `hostSrc`/`hostSource` partly, and the real-probe error branches.
- Build: `CGO_ENABLED=0` builds for linux and darwin.
- Checksums: go.sum hashes were not re-verified against sum.golang.org; `go build` accepted them. No fetched files other than Go modules.
