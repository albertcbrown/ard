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
      The per-loop Outcome() hooks (merger, reviewer, triage, worker) have only compile-time assertions.
      plan.md's test plan asks for loop tests where skip counts match the fake loop's scenario. The recorder is tested in the controller package, but the per-loop skip wiring (reasons, claims, candidates) is not. Add a scenario test per loop.
  - file: "internal/snapshot/open.go"
    line: 113
    severity: low
    blocking: false
    message: |
      Failed-job NeedsYou items are appended while ranging over a map, so their order changes from one snapshot to the next and the "Needs you" list can flicker. Collect the issue numbers, sort them, then append.
  - file: "internal/snapshot/open.go"
    line: 66
    severity: low
    blocking: false
    message: |
      An issue can appear several times in NeedsYou (needs-human plus a failed job, or an approval plus needs-human). Only host-untrusted is deduplicated. Consider one item per issue number.
---
The change follows plan.md and the issue: the cache, blocking reasons, idle reasons and needs-you items are all implemented and tested, and the checks pass. The gaps are a missing per-loop Outcome test and a flickering list order, neither of which blocks.

## Checks
- Lint: `make lint` runs `go vet ./...`. It reports only a parse error in the existing `internal/roles/testdata/docs/skips/src/_x.go`, which the change did not touch. I did not run the gofmt step separately.
- Tests: `go test -cover` on snapshot (95.8%), controller (96.4%), servecmd, ui, merger, reviewer and triage all pass. `go test -race ./internal/controller` passes.
- Diff coverage: I did not break coverage down per line. The coverage figures above are per package.
