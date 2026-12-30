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
## UX

No new command, flag, key, config key, label or status word. "Triage-waiting" is defined as in Design, "Release". "Gate-waiting" is every other `ard:waiting` issue.

### Flows

**A triage role ends blocked on open links.** The maintainer sees the normal close-out comment ending with the re-triage line, and the issue gets `ard:waiting`, not `ard:needs-human`. Nothing to do.

**Blockers close as completed.** One "unblocked" comment names the roles that run again, and `ard:waiting` goes.

**ard cannot wait.** The normal `blocked` comment and `ard:needs-human`. When the issue has a link (or the link read failed), one extra line says why.

**Command center and digest.**
- Triage-waiting and gate-waiting issues share the status word `waiting`, the `~` mark and the text `waiting #741,#745`. The issue list, dashboard, master-detail, issue page and digest count (`Waiting on dependencies: N`) need no change.
- Stage board (`internal/ui/stages.go`): a triage-waiting issue is a card in **Intake**, never in **Waiting on you** and never shown as `pending`. Mark `~`, state `waiting`, role is the last role that ran, detail line as under Messages. Without this, the `o.Block != nil` loop puts it in **Waiting on you**. Gate-waiting cards stay as they are.
- Put the triage-waiting test in one new helper in `internal/labels` (for example `TriageWaiting(labels []string) bool`), used by both release and the board. Add a board test.

### Messages

**Close-out comment, waiting.** The header stays `**ard · triage:<role> · blocked**`. The last line of the comment, in its own paragraph after everything else:
- One blocker: `ard re-triages this when #A closes.`
- Two: `ard re-triages this when #A, #B close.`
- Three or more: `ard re-triages this when #A, #B, #C close.`

Numbers are in ascending order.

**Close-out comment, fallback to needs-human.** Add one line, the first cause that applies. An issue with no links and a successful read gets no extra line (today's comment).
- `ard will not wait: #A was closed as not planned.` (or `as duplicate`)
- `ard will not wait: the "Blocked by" links form a cycle: #N → #A → #N.`
- `ard will not wait: #C is a prerequisite but is not under "Blocked by".`
- `ard will not wait: it could not read the "Blocked by" links.`

**Unblocked comment, triage-waiting.** Gate-waiting keeps today's text.

```
**ard · triage · unblocked**

Every issue this one was blocked by has closed. ard re-runs `triage:architect`, `triage:engineer`.
```

List the outstanding roles (`triage:lead` for `ard:pending`), plus `triage:engineer` when its `:done` is removed. Only when the issue had `ard:approved`, append to the paragraph: ``The approval is cleared; add `ard:approved` again once triage finishes.``

**Dropped blocker, triage-waiting** (posted once per blocker):

```
**ard · triage · needs a human**

#A was closed as not planned, so ard will not wait for it. A maintainer can remove it from "Blocked by" and remove `ard:needs-human`; triage then runs again.
```

Use `as duplicate` for a duplicate.

**Board detail line** (triage-waiting card): `waiting #741,#745 -> triage re-runs when they close`.

**Blocking glossary** (`internal/snapshot/blocking.go`, `BlockWaiting`). The text is unchanged. The clear action becomes `close the blocking issues; if no links are left, remove ard:waiting`.

**Label description** (`internal/labels/colors.go`): `ard: waiting on a blocking issue; ard resumes triage or starts the worker when it closes`.

### Design files

none
