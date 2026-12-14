---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/merger/loop.go"
    line: 7
    severity: low
    message: |
      The new mirror import sits among the standard-library imports instead of the module group.
      The same placement is in internal/reviewer/loop.go and internal/reviewfix/loop.go. gofmt accepts it, but goimports would move it. Move it into the github.com/albertcbrown/ard group.
---
The change moves candidate selection for triage (including the gate and fan-in), workers, reviewers, reviewfix and the merger's priority sort to the mirror. Live re-reads before each claim are kept, and the new tests cover the ready path with no BlockedBy calls, a stale-mirror abort, and an unloaded mirror. Approved.

## Checks
- Lint: `make lint` runs `go vet ./...`. It reports only `internal/roles/testdata/docs/skips/src/_x.go: expected ')', found 'EOF'`. That fixture is not in the diff, so it predates this change.
- Tests: `go test` on mirror, triage, worker, reviewer, reviewfix and merger passes.
- Diff coverage: no coverage profile was run. I checked by reading that the new mirror tests exercise the Candidates filter and sort, the mirror blocker path with its live fallback, the stale-claim abort and the unloaded mirror.
