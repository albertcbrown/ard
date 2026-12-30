# Plan for #1420

## Design

### Approach

A blocked triage result with a live open link becomes a second kind of `ard:waiting`. It reuses the label, the approvals watch and the dependency wake. No new label, state table or config key.

**Close-out.**
- `Prepare` handles `status: blocked` from a triage job only. It reads the issue's blockers live through a new `Deps` hook (`Reader.BlockedBy`) and stores the open in-repo numbers in the persisted `Plan`, so `Build` stays pure and Resume is consistent. A dry run reads too.
- It waits when all of these hold: at least one open in-repo blocker; no blocker closed as not planned or duplicate; no cycle through this issue (`deps.WouldCycle`).
- Otherwise, including a failed read (log it), today's `needs-human` result stands.
- Waiting result: new outcome `OutcomeWaiting` (header word stays `blocked`), `Terminal` is `ard:waiting`, `Remove` is only `:running`. The request label (`ard:pending` for the lead) stays and no `:done` is added.
- The comment ends "ard re-triages this when #A, #B close."
- After the labels are applied, append event `triage_blocked` with the job, issue, role and `{"blockers":[...]}`. An append failure only logs.
- `WakeTargets` returns nothing for this outcome.

**Missing links: fall back, never add.** ard does not parse prose and adds no link here. If the role file's `blocked_by` (engineer only) has a `prerequisite` entry that is not among the issue's links, use `needs-human`. A blocker named only in text is not detected at once: the role re-runs after the linked blockers close, ends `blocked` with no open link, and then gets `needs-human`. No prompt or role-file format change.

**Claim.** All triage selection and admission excludes `ard:waiting`. Without this the role would be claimed again at once. It also pauses sibling triage roles on that issue until the blockers close.

**Release.** A waiting issue is *triage-waiting* when a triage request label has no matching `:done` (`ard:pending` counts as the lead's request while `ard:triage:lead:done` is absent). Read this from the mirror's labels, so it survives a state rebuild. Anything else is gate-waiting and keeps today's steps unchanged.

For triage-waiting, `releaseWaiting`:
1. Confirms with a live `BlockedBy` read that no blocker is open. If one is, or the read fails, do nothing. This stops a stale mirror from re-running the role early.
2. Removes `ard:approved`.
3. If `ard:triage:engineer:done` is present, removes it so the plan is refreshed.
4. Re-adds the outstanding request labels (idempotent; `ard:pending` for the lead).
5. Comments that the blockers closed and triage runs again.
6. Removes `ard:waiting` last.

It does not request the engineer if the engineer was never requested.

**Dropped blocker.** The triage gate never sees a triage-waiting issue, so the approvals watch must escalate it. A new `ApprovalWatch.Dropped` hook comments, adds `ard:needs-human` and removes `ard:waiting`. It does nothing for gate-waiting issues, which the gate still handles.

**Not included.** The optional skip-claim for split stages is out of scope.

### Affected modules

- `internal/closeout/closeout.go`: new `Deps` hook for blockers, new `Deps` event appender, `triage_blocked` written in `finish`.
- `internal/closeout/prepare.go`: the blocker read and the decision.
- `internal/closeout/plan.go`: new `OutcomeWaiting`, new `Plan` field for the blocker numbers.
- `internal/closeout/comment.go`: `headerWord` and `RenderComment`.
- `internal/costs/rows.go`, `internal/reaper/reaper.go`, `internal/reaper/finish.go`: add `OutcomeWaiting` beside `OutcomeNeedsHuman` in their outcome switches. Check other string consumers of the outcome.
- `internal/state/events.go`: new `EventTriageBlocked = "triage_blocked"`.
- `internal/triage/loop.go` (`excluded`), `internal/triage/candidates.go` (the mirror `Without` list): add `labels.Waiting`. `admit.go` follows through `excluded`. Check that no gate path relies on `excluded`.
- `internal/servecmd/release.go`: branch on triage-waiting; new dropped-blocker function.
- `internal/servecmd/serve.go` (`registerLoops`) and `reaping.go` (`closeout.Deps`): wiring.
- `internal/controller/approvals.go`: new `Dropped` hook.
- `internal/labels/labels.go` and `catalogue.go`: widen the `ard:waiting` comment and description; update label testdata if it changes.
- `internal/snapshot/blocking.go`: check that the waiting text does not claim a plan exists.
- `docs/proposal.md`: label table, the `status:` comment in the .ard/ contract, the triage claim filter, "Dependencies".
- `docs/site/labels.md`, `index.md`, `troubleshooting.md`, `roles/triage.md`.
- Tests: GitHub fake tests for waiting (one comment, one event), no link, dropped blocker, unlinked prerequisite, release re-requesting the lead and a non-lead role, no claim while waiting, and dry run recording label changes in the ledger only. The existing gate-waiting release tests must still pass.

### ADR

ADR needed: no. This extends the existing waiting and dependency design, which `docs/proposal.md` records, and reverses no decision.
