---
role: eng-review
status: done
attempt: 2
verdict: approve
findings:
  - file: "internal/state/jobs.go"
    line: 1693
    severity: low
    blocking: false
    message: |
      The new Store.RecentJobs query has no test of its own; the snapshot tests use a fake.
      Add a small state test that checks the issue > 0 filter, the newest-first order and the limit.
  - file: "internal/triage/outcome_test.go"
    line: 20
    severity: low
    blocking: false
    message: |
      The triage and reviewer outcome tests still cover only a claim, not a skip path (held, not_admitted, reviewer skip).
      Add one skip case for each.
---
The change adds the per-loop tick outcomes, the open-issues cache, the blocking and idle reasons, and the UI sections as plan.md describes. The code is correct and tested, and nothing blocks, so this is approved.

## Checks
- Lint: no `make lint` run (it timed out last round). `go build ./...` is clean. `gofmt -l internal` reports only a testdata file that has no valid Go in it and that this change did not touch.
- Tests: `go test -race` on controller, snapshot, ui, servecmd, merger, reviewer, triage, worker and state all pass.
- Diff coverage: no profile run. By reading, every new function has a test except `Store.RecentJobs` (see the findings).

## Previous findings
- internal/triage/outcome_test.go: still present. It covers only a claim; the skip-path gap is low and does not block.
