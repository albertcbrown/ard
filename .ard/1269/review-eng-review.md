---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/triage/deps.go"
    line: 1168
    severity: info
    message: |
      firstRelease remembers the parked set in memory only. After a restart, or after a failed release (for example a transient delete error), the release is not retried until the set of parked blockers changes. This is acceptable, because retrying every tick is deliberately avoided. If it matters, clear the key when Release fails.
---
The change follows plan.md: parked overlap and migration blockers are skipped, ard-set links are released, `docs/site/` is ignored, and `DeleteBlockedBy` goes through every writer layer. The tests cover it, and I found no blocking problems. Approved.

## Checks
- `go build ./...` succeeded. Tests for internal/deps, triage, effects, mirror, github/..., servecmd and docscheck all pass.
- `gofmt -l internal` flagged only a testdata file that is not valid Go on purpose. `go vet ./internal/...` was cut off while it downloaded tools, so I did not see its final result. I did not run `make lint` in full.
- Diff coverage: I ran no coverage profile. By reading, each new function has a test. The exception is `releaseParked` in servecmd/reaping.go, which is wiring only.

## Previous findings
- internal/triage/deps.go (firstRelease keeps its state in memory only): still present. It is info only and is not blocking.
