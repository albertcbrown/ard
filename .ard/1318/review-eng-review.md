---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/closeout/wake.go"
    line: 73
    severity: low
    message: |
      The reflowed `wake` doc comment is split mid-sentence ("It runs after every label" now sits on its own short line after the new "Order:" line), and the `dependencies` comment line at 87 is very long. Rewrap both comments.
---
The change runs the Dependencies hook before `:done` and the wake. It also makes the triage gate and the worker claim wait on open triage close-outs. That covers both gaps in the issue, and the tests cover the ordering, the resume and both busy checks. Approved.

## Checks
- Lint: no `make lint` was run. `go vet` could not finish in the time available because the module download was slow. I did not run a substitute linter.
- Tests: `go test ./internal/closeout ./internal/triage ./internal/worker` passes.
- Diff coverage: no coverage profile was run. By reading, every added line is exercised: the ordering and resume tests for closeout, the "triage close-out open" gate case, and the "triage job in close-out" candidate case.
- The docs in `docs/proposal.md` state the order (links, then `:done`, then wake), as the issue asks.
