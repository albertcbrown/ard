---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/worker/outcome_test.go"
    line: 6
    severity: high
    blocking: true
    message: |
      The per-loop Outcome() tests plan.md asks for are not written; each is only a compile-time interface assertion.
      plan.md's test plan says "Loop tests for each Outcome(): skip counts match the fake loop's scenario". The worker's report also lists this as open.
      The same stub is in internal/merger/outcome_test.go:6, internal/reviewer/outcome_test.go:6 and internal/triage/outcome_test.go:6.
      These tests cannot fail on wrong skip counts, claims or candidates, and those numbers feed the idle reason. Add a scenario test per loop that runs a Tick against fakes and asserts Candidates, Claims and Skips.
  - file: "internal/snapshot/open.go"
    severity: medium
    blocking: false
    message: |
      The worker's report says NeedsYou items can flicker with map iteration order and can repeat for one issue. Sort NeedsYou deterministically and dedupe by issue and code. plan.md step 7 asks for dedupe by code.
---
The loop Outcome() tests that plan.md requires are only interface assertions, so the skip counts that drive the idle reason are untested. This needs changes. The rest of the design follows plan.md.

## Checks
- Lint: `make lint` did not finish in the time limit. Before it timed out it printed a parse error for `internal/roles/testdata/docs/skips/src/_x.go`, which this change does not touch.
- Tests: `go test -race` on the changed packages did not finish in the time limit, so I did not verify it. The worker reports its own run passed.
- Diff coverage: not run. By reading the code, the per-loop Outcome() paths in worker, triage, reviewer and merger are not exercised by any scenario test.
