---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/servecmd/disknotice.go"
    line: 20
    severity: medium
    blocking: false
    message: |
      newDiskGate still has no test, though plan.md's test plan asks for one: k8s builds the gate with ardRoot only, local with ardRoot and the clone.
      The issue's k8s rule (only the controller's own volumes) is unchecked. Add a test that inspects the paths, for example through a recording probe.
  - file: "internal/servecmd/disknotice.go"
    line: 92
    severity: low
    blocking: false
    message: |
      The CreateComment failure path (retry on the next tick, posted unchanged) is still untested. Add a fake that errors once and then succeeds, and assert one comment results.
---
The low-disk gate matches the issue and plan: hysteresis, a `disk` verdict that takes no slot, one log per episode, a Needs-you item, status comments and the docs update. It has no blocking defects. The two small test gaps from the previous round remain.

## Checks
- Lint: not run. The previous round's `make lint` stopped on a testdata parse error that is not in the change, so I did not repeat it.
- Tests: `go test ./internal/hoststat ./internal/pool ./internal/snapshot ./internal/servecmd` passes.
- Diff coverage: not measured with a profile. By inspection, everything except `newDiskGate` and the comment-failure path is tested.

## Previous findings
- internal/servecmd/disknotice.go (newDiskGate untested): still present
- internal/servecmd/disknotice.go (CreateComment failure untested): still present
- internal/hoststat/diskgate.go (probe under the pool lock): still present; it is bounded by the 2 s timeout and the 10 s cache and matches the plan, so it is accepted and not repeated.
