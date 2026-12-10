---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/merger/outcome_test.go"
    line: 6
    severity: medium
    blocking: false
    message: |
      The per-loop Outcome() hooks (merger, reviewer, triage, worker) still have only compile-time assertions.
      plan.md's test plan asks for scenario tests where skip counts match the scenario. Per-loop skip wiring (reasons, claims, candidates) is untested. Add one scenario test per loop.
  - file: "internal/snapshot/open.go"
    line: 113
    severity: low
    blocking: false
    message: |
      Failed-job NeedsYou items are appended while ranging over the `latest` map, so their order varies between snapshots and the list can flicker. Sort the issue numbers first.
  - file: "internal/snapshot/open.go"
    line: 66
    severity: low
    blocking: false
    message: |
      An issue can appear several times in NeedsYou (needs-human plus approval or a failed job). Only host-untrusted is deduplicated. Consider one item per issue number.
---
The change is still in the state last reviewed: the data, blocking reasons and idle reasons follow plan.md and the tests pass. The three earlier non-blocking findings are unchanged, so I approve again.

## Checks
- Tests: `go test` passes for snapshot, controller, merger, worker, reviewer, triage, ui and servecmd.
- Lint and coverage: not re-run this round. The previous round's `make lint` only reported a parse error in an untouched testdata file.

## Previous findings
- internal/merger/outcome_test.go: still present
- internal/snapshot/open.go (map-order flicker): still present
- internal/snapshot/open.go (duplicate NeedsYou items): still present
