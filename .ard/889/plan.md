# Plan for #889

## Implementation

### Steps
Chosen fix: a variant of the first proposed option, applied in the gate. `ard:pending` together with `ard:triage:lead:done` is never a legitimate state: the lead's close-out removes `ard:pending` when it adds `:done`, and the network-round bounce clears the lead's `:done` before it adds `ard:pending` (`internal/closeout/plan.go`, `Plan.Clear` / `Plan.Requests`). The lead is never claimed while its `:done` is present, so the pair is a stale re-applied label. The gate therefore removes it and carries on, which keeps the regate comment's instructions as they are. Nothing in `internal/closeout` changes.

1. `internal/triage/fanin.go`, `gateIssue` (after the `closeout.LeadWorker` read, before `decideFanIn`): when `hasLabel(is.Labels, labels.Pending)` and `hasLabel(is.Labels, labels.Done(labels.StageTriage, leadRole))` and not `t.dry`, call `l.d.Effects.RemoveLabel(ctx, n, labels.Pending)`, wrap an error as `triage gate issue %d: remove %s: %w`, log `t.log.Info("triage.gate_stale_pending", "issue", n, "reason", "lead-done")`, and drop `labels.Pending` from the local `is.Labels` copy (new small helper `withoutLabel([]string, string) []string` next to `hasAny`/`hasLabel` in `internal/triage/intake.go`) so the same tick goes on to decide. In dry-run log `triage.would_remove_label` at info and write nothing; the fan-in then still skips. Reason: this is the #865 state; it needs no manual cleanup after the change.
2. `internal/triage/fanin.go`, `gateIssue`, `case fSkip`: log at info when the issue carries `labels.Approved`: `t.log.Info("triage.gate_skip", "issue", n, "reason", res.Reason)` (reasons are fixed text, never issue text). Keep silent otherwise so unapproved issues do not spam the log each tick. Also log `fWait` at info when approved (keep debug otherwise). `decideFanIn` stays pure and unchanged.
3. `docs/proposal.md`: in the label rules paragraph (the line starting "**Agents never touch labels.**") and the gate paragraph (the line starting "**A deterministic gate starts the worker.**") add: a re-applied `ard:pending` on an issue whose lead `:done` is present is removed by the gate with an info log `triage.gate_stale_pending`; and an approved issue the gate skips or waits on logs its reason at info. The regate comment texts in `internal/triage/intake.go` (`regate`) and `fanin.go` (`regateAfterTriage`) stay as they are. Conflicts with #881 to #884 on docs/proposal.md are possible but in other sections.

### Network inputs
None.

### Test plan
Command: `make lint test` (targeted: `go test ./internal/triage/`). Tests use the `gateHarness` / `h.ready` / `h.seedLead` helpers in `internal/triage/fanin_test.go`.
- `TestGateStalePending` (new, `internal/triage/fanin_test.go`): `h.ready("ard:triage:engineer", "ard:triage:engineer:done", labels.Pending)` with `gateHarness(t, false)`; one tick. Expected: `ard:pending` removed, `ard:worker:engineer` added, one gate event with verdict `start`.
- Same with `gateHarness(t, true)`: seed an `ard:approved` labeled event by a collaborator after `tDone` (copy the setup from `TestGateApproval`); expected `verdict=start` and no `ard:pending` left. This is the issue's regression: regate, re-apply as instructed, triage done, approved, start.
- Stale pending with `ard:needs-human`: unchanged (search guard and gate guard skip it; pending stays). Expected no writes.
- Stale pending in dry-run (`h.dry` option, as `TestDryRunWouldClaimAndStop`): no writes, pending stays.
- Approved issue skipped logs at info: capture the log in the harness (check how `harness_test.go` builds its logger) and assert `triage.gate_skip` with the reason for an approved issue in a skip case (for example `ard:worker:engineer` present is excluded by the search, so use an `fWait` case: `ard:triage:architect` requested and not done, approved). An unapproved waiting issue logs nothing at info.
- `TestDecideFanIn` keeps its "lead re-requested" case unchanged (the pure function is not changed).
- Idempotence: a second tick writes nothing (`h.writes()` unchanged), as in `TestGateStartsWorker`.
- Failure: `RemoveLabel` error from the fake (see how `TestClaimFailures` injects faults) is returned from the tick joined, and no worker label is added that tick.

### Risk
Low. The change is confined to the triage gate's stale-state handling and log lines. Not touched: protected paths, public interfaces, migrations. Reason for care: the gate now writes a label, so it must not race the network-round bounce; that bounce clears the lead's `:done` before it adds `ard:pending`, so the pair never appears there. Concurrency: the label removal is idempotent (a missing label is not an error in the fake and the GitHub client).

### Size
S. Files: `internal/triage/fanin.go`, `internal/triage/intake.go` (helper), `internal/triage/fanin_test.go`, `docs/proposal.md`.
