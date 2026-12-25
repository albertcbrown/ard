---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/triage/deps.go"
    line: 253
    severity: medium
    blocking: false
    message: |
      firstRelease records the parked set before the release runs, so a transient failure (list issues, delete, reverse add) is never retried until the set of parked blockers changes or the process restarts.
      Release logs and swallows errors, so the gate cannot tell. The issue would then stay waiting on a parked blocker, which is the deadlock this change removes. Have the hook report whether it finished, or clear the key when it fails, and add a test for that.
---
The change covers all five items in the issue: parked blockers are skipped when linking, links to newly parked blockers are released, `docs/site/` is ignored, `DeleteBlockedBy` exists in every layer, and the `blocked_by_parked` log is added. The tests pass and the added code is mostly covered. One non-blocking gap remains: a failed release is not retried.

## Checks
- Lint: `make lint` aborted on a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a testdata file the change does not touch. It showed nothing about the changed files.
- Tests with coverage: `go test -cover` on deps, triage, effects, github, mirror and servecmd all pass. New functions `PlanRelease` (95.7%), `Release` (83.6%) and `Runner.release` (78.9%) are covered. The uncovered lines are mostly error paths, for example `effects/live.go` `DeleteBlockedBy` at 60% and `Runner.Release` at 50%.
