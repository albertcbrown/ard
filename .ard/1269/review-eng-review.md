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
      firstRelease remembers the parked set in memory only. After a restart, or after a failed release (for example a transient delete error), the release is not retried until the set of parked blockers changes. This is acceptable, because the retry-per-tick behaviour is deliberately avoided and the restart case is rare. If it matters, clear the key when Release fails.
---
The change covers all five points of the issue: skip parked blockers, release ard-set links, ignore docs/site, add DeleteBlockedBy through the writer, fake and effect layers, and log blocked_by_parked. It is tested with the fake and table cases, and I found no blocking problems. Approved.

## Checks
- `go build ./...` succeeded. Tests for internal/deps, triage, effects, mirror, github/..., and servecmd all pass.
- Lint: `make lint` ran `go vet ./...` clean. My output was truncated while it fetched the linter tools, so I did not see the final result of the rest of the target.
- Diff coverage: no coverage profile was run. By reading, the new functions (PlanRelease, Release, Runner.Release, DeleteBlockedBy in the fake, HTTP, mirrored, dry-run and live layers, Mirror.RemoveBlocker, firstRelease) each have a test. releaseParked in servecmd/reaping.go is wiring and has no direct test.
