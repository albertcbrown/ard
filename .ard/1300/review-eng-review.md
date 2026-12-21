---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/controller/status.go"
    severity: medium
    blocking: false
    message: |
      The issue's item 5 asks that the `ard status` issue (#1253) also count issues held by each rule. The change only adds the daily digest count.
      Add the per-rule counts to the status issue, or say in the PR that this is deferred.
  - file: "internal/triage/escalate.go"
    line: 70
    severity: low
    blocking: false
    message: |
      In dry-run, gateEscalate logs `triage.would_escalate` on every tick, including for a plan a human already released, because the release check runs after the dry-run return.
      Move the dry-run return after escalationReleased (a read-only check) so the log shows only what would really be written.
---
The change matches plan and issue: it parses and validates `size`, `risk` and `areas`, adds config validation, and applies the rules in the gate before approval and before a worker starts. It fails closed on missing values and has table-driven gate tests. Approved. The `ard status` counts are the one acceptance item I did not find.

## Checks
- Lint: `make lint` runs `go vet` and a gofmt check. I ran `go vet` on the changed packages and it was clean. `gofmt -l` reports only the testdata fixture `internal/roles/testdata/docs/skips/src/_x.go`, which this change does not touch.
- Tests: `go test` on triage, closeout, config, digest, starterdrift and roles passes.
- Diff coverage: not measured. The new functions (`decideEscalation`, `gateEscalate`, `escalationReleased`, `TriageOf`, `areasOf`) each have direct tests, which I read.
