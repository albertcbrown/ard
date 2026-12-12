---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/servecmd/disknotice.go"
    line: 19
    severity: medium
    blocking: false
    message: |
      newDiskGate has no test, though plan.md's test plan asks for one: k8s builds the gate with ardRoot only, local with both ardRoot and the clone.
      The k8s-only-controller-volume rule from the issue is therefore unchecked. Add a small test that inspects the paths (for example through a probe that records the paths it is asked about).
  - file: "internal/servecmd/disknotice.go"
    line: 84
    severity: low
    blocking: false
    message: |
      The CreateComment failure path (the notice is retried on the next tick, posted stays unchanged) is not tested. Add a fake Effects that errors once and then succeeds, and assert one comment results.
  - file: "internal/hoststat/diskgate.go"
    line: 54
    severity: low
    blocking: false
    message: |
      On a cold or stale cache the probe runs under the pool lock with one 2 s context shared across all paths. A hung volume could stall Offer for up to the timeout once per 10 s. This is bounded and matches the plan, so it is acceptable; a background refresher would remove it.
---
The change implements the low-disk gate as plan.md describes: a new `disk` verdict with hysteresis, one `pool.disk_low` log per episode, a Needs-you item that also shows under k8s, status-issue comments and the docs paragraph. It has no blocking defects; the only gaps are small test omissions.

## Checks
- Lint: `make lint` ran `go vet ./...` and stopped on `internal/roles/testdata/docs/skips/src/_x.go` (a testdata parse error that is not in the change). I did not get a clean lint result.
- Tests: `go test` passes for hoststat, pool, snapshot, servecmd and ui.
- Diff coverage: not measured with a profile. By inspection the thresholds, episodes, cache, errors, pool verdict, snapshot and notice loop are all tested. `newDiskGate` and the comment-failure path are not.
- Plan step 7 (UI): the UI does not key on `ReasonBudget` or the `Waiting` reasons, so no UI change was needed. This matches the worker's report.
