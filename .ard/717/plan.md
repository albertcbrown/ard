# Plan for #717

## Implementation

### Steps
1. `internal/controller/approvals.go`: add `WakeStart = "start"` to the "Wake reasons" const block (next to `WakeUnblocked`), so the log reads `controller.wake reason=start loops=[workers]`.
2. `internal/triage/loop.go`: add to `Deps` (new field) `Wake func(reason string, names ...string)` with a comment: the controller's `WakeLoops`; nil does nothing. Add `started bool` (new) to the `tick` struct.
3. `internal/triage/fanin.go`, `gateReady`: after the `AddLabels` call succeeds (and after the `triage.gate verdict=start` log), set `t.started = true`. `gateReady` is only reached after the `t.dry` early return in `gateIssue`, so dry-run never sets it. Holds (human verdict, regate, not approved) return before the label is added, so they do not set it.
4. `internal/triage/fanin.go`, `fanIn`: after the loop over hits, `if t.started && t.l.d.Wake != nil { t.l.d.Wake(controller.WakeStart, "workers") }`. One wake per tick. Check that the file imports `internal/controller` (loop.go already does; add the import if fanin.go lacks it). The wake also fires if a later issue in the same tick errored, since the label was already added.
5. `internal/servecmd/triage.go`: in the `triage.Deps{...}` literal add `Wake: w.wakeLoops` (existing method in `internal/servecmd/wake.go`; a no-op before the controller exists).
6. `docs/proposal.md` (hand-offs paragraph, line ~317, "Hand-offs wake the next loop too"): add a sentence that the triage gate's `start` verdict wakes workers (`reason=start`), once per tick, never in dry-run. Check docs/site for a list of wake reasons and update it if one exists.

### Network inputs
None.

### Test plan
Command: `make lint test`.
- `internal/triage/fanin_test.go`, `TestGateStartsWorker` (extend, or a new `TestGateWakesWorkers`): the harness sets a recording `Wake` in `Deps` (via a new harness option or field in `internal/triage/harness_test.go`). Ready issue, require_approval false, one tick: wake called once with reason `"start"` and names `["workers"]`.
- Several ready issues in one tick: exactly one wake call.
- Hold cases, no wake: human verdict (`TestGateHuman` setup), body-hash regate (`TestGateBodyHash`), require_approval with no approval (`TestGateApproval`), wait verdicts, no plan.
- Dry-run: ready issue under dry-run, no label added, no wake.
- Nil `Wake`: the existing tests (no wake set) still pass and do not panic.
- `internal/servecmd/triage_test.go`: confirm the loop still builds. No new case needed.

### Risk
Low. Internal controller change; no public interface, migration, protected path or concurrency change beyond a call that the wake machinery already debounces. The wake is a hint: if it is lost, the 5-minute poll still picks the issue up.

### Size
S (about 40 changed lines, plus tests). Files: `internal/controller/approvals.go`, `internal/triage/loop.go`, `internal/triage/fanin.go`, `internal/servecmd/triage.go`, `docs/proposal.md`, `internal/triage/fanin_test.go`, `internal/triage/harness_test.go`.
