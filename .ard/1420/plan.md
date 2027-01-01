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
## Docs

"Triage-waiting" and "gate-waiting" are as defined in Design. Worker `blocked` results and `needs-human` results are unchanged, so no page may imply otherwise. Quote comment wording exactly as in UX, "Messages".

### Docs to change

- `docs/proposal.md`:
  - Label grammar paragraph (starts "Every label starts with `ard:`"), the "One mirror read per role per poll" paragraph, and step 1 of the triage poll list: triage selection also excludes `ard:waiting`. Do not add this to the worker or reviewer rules.
  - `ard:waiting` row of the label table: set by the triage gate or triage close-out (controller). It means either planned and waiting for a worker start, or a triage role ended `blocked` on an open "Blocked by" issue. The approvals watch releases both when every blocker closes as completed.
  - `status:` comment in the role-file frontmatter block: `blocked`, `needs-human` and `needs-network` keep their rules, except that a triage `blocked` with an open in-repo "Blocked by" link adds `ard:waiting` instead of `ard:needs-human`.
  - "Dependencies": qualify "only the worker start waits" (it holds for a role that can plan now). Add a paragraph covering:
    - the three conditions for waiting (open in-repo blocker, none closed as not planned or duplicate, no cycle), with the live read, also in dry-run;
    - the fallback to `needs-human`: a condition fails, the read fails, or a `prerequisite` in the engineer's `blocked_by` is not linked; ard adds no link and parses no prose;
    - `:running` removed, request label kept, no `:done`, one comment ending `ard re-triages this when #A, #B close.`, one `triage_blocked` event with the blocker numbers;
    - every triage role on the issue pauses while it waits;
    - release: live confirmation that no blocker is open, clear `ard:approved`, remove `ard:triage:engineer:done` if present, re-add the outstanding request labels, comment, remove `ard:waiting` last; an engineer never requested is not requested;
    - a dropped blocker is escalated by the approvals watch (comment, `ard:needs-human`, `ard:waiting` removed), not by the gate;
    - removing the last link does not release the issue; removing `ard:waiting` by hand does;
    - split stages get no skip-claim: they are triaged and then wait.
  - Approvals watch text in the pool paragraph ("One pool of job slots"): "makes no GitHub call" and the release steps apply to gate-waiting issues. A triage-waiting release makes the live blocker read and runs the steps above, and the watch itself escalates its dropped blockers.
  - "Command center, view 2 (Agents)": a triage-waiting issue is an Intake card (`~`, `waiting`, detail `waiting #741,#745 -> triage re-runs when they close`), never under Waiting on you.
- `docs/site/labels.md`:
  - `ard:waiting` row: set by the controller; a triage role or the worker start is waiting on an open issue.
  - "Blocked by": replace "Only the worker start waits" with the two cases (triage ends `blocked`, or a finished plan waits for the worker start). Say what a triage-waiting issue does: its triage pauses, ard re-runs the blocked role when all blockers close as completed, and no human action is needed. Say that `ard:approved`, if present, is cleared, and that a fresh one is needed after triage finishes. Say that a triage `blocked` with no open link, or with an unlinked prerequisite, gets `ard:needs-human`. Say that after removing the last link you remove `ard:waiting` yourself.
  - Same section, dropped blocker on a triage-waiting issue: remove it from "Blocked by" and remove `ard:needs-human`; triage then runs again.
- `docs/site/troubleshooting.md`, "An issue has `ard:waiting`": cover both cases. Triage-waiting re-runs triage on its own; gate-waiting re-plans and needs `ard:approved`. Unlinking the last blocker does not release a triage-waiting issue, so remove `ard:waiting`. Keep the not planned, duplicate and cycle outcomes.
- `docs/site/index.md`, `ard:waiting` row: "Triage or the worker start is waiting on an open issue. ard resumes when every blocker closes (see [Blocked by](labels.md#blocked-by))".
- `docs/site/roles/triage.md`, "Labels": the `ard:needs-human` bullet must not say every `blocked` role stops. Add an `ard:waiting` bullet: a role that ends `blocked` on an open "Blocked by" issue waits and re-runs when the blockers close; otherwise it gets `ard:needs-human`.
- `docs/site/getting-started.md`, the paragraph on the Intake column: add that a triage role blocked on an open linked issue also shows `ard:waiting` in Intake and re-runs by itself.
- `docs/site/command-center.md`, "2 Agents": Intake also holds triage-waiting issues; they are not under **Waiting on you**.

### Docs not changed

- `README.md`, `docs/layout.md`: they do not describe this behaviour, and no package or file is added.
- `docs/site/operations.md`: its approvals-watch pause rule and digest "Waiting on you" list stay true.
- `docs/site/configuration.md`, `docs/site/keys.md`: no new or changed key, setting or command.
- `docs/site/roles/index.md`, `roles/workers.md`: the status values and the worker's `blocked` result are unchanged.
- `.ard/PRODUCT.md`, role prompts: owner-maintained, and no role-file format change.
- ADRs: none (see Design).
## Implementation

### Steps

1. `internal/state/events.go`: add `EventTriageBlocked = "triage_blocked"` beside the other event constants (new). Reason: the event type close-out records.
2. `internal/labels/labels.go`, `colors.go`: widen the `ard:waiting` comment and description to the UX text; add `TriageWaiting(labels []string) bool` (new): true when `ard:waiting` is present and a triage request label (`ard:triage:<role>`, or `ard:pending` for the lead) has no matching `:done`. Update label testdata if it changes. Used by release and the stage board.
3. `internal/closeout/plan.go`: add `OutcomeWaiting` and a `Plan` field for blocker numbers (new). `closeout.go`: add `Deps` hooks for a live blocker read (`github.Reader.BlockedBy` shape) and an event appender (new); write `triage_blocked` with `{"blockers":[...]}` in `finish` after labels are applied (append failure only logs). `prepare.go`: for a triage `blocked` result, read blockers (also in dry-run); wait when at least one open in-repo blocker, none closed as not planned or duplicate, no cycle (`deps.WouldCycle`), and the engineer role file has no unlinked `prerequisite` in `blocked_by`; else keep `needs-human`, with the one-line reason per UX. Waiting plan: Terminal `ard:waiting`, Remove only `:running`, no `:done`. `comment.go`: `headerWord` stays `blocked`; `RenderComment` adds the final "ard re-triages this when #A, #B close." paragraph (ascending) and the fallback lines. `wake.go`: `WakeTargets` returns nothing for `OutcomeWaiting`.
4. `internal/costs/rows.go`, `internal/reaper/reaper.go`, `internal/reaper/finish.go`: add `OutcomeWaiting` wherever `OutcomeNeedsHuman` is switched on; grep for other outcome consumers.
5. `internal/triage/loop.go` (`excluded`) and `internal/triage/candidates.go` (the `Without` list at line ~65): add `labels.Waiting`, so a waiting issue is not claimed and sibling triage roles pause. Confirm no gate path relies on `excluded`.
6. `internal/servecmd/release.go`: in `releaseWaiting`, branch on `labels.TriageWaiting`. For triage-waiting: live `BlockedBy` check (do nothing if any open or the read fails), remove `ard:approved`, remove `ard:triage:engineer:done` if present, re-add outstanding request labels (`ard:pending` for the lead), post the "unblocked" comment per UX, remove `ard:waiting` last. Gate-waiting path unchanged. Add the dropped-blocker function (comment, `ard:needs-human`, remove `ard:waiting`; triage-waiting only).
7. `internal/controller/approvals.go`: add `ApprovalWatch.Dropped` hook and call it for triage-waiting issues with a blocker closed as not planned or duplicate. Wire it and the new `closeout.Deps` hooks in `internal/servecmd/serve.go` (`registerLoops`) and `reaping.go`.
8. `internal/ui/stages.go`: a triage-waiting issue is an Intake card (mark `~`, state `waiting`, detail `waiting #741,#745 -> triage re-runs when they close`), never under Waiting on you. `internal/snapshot/blocking.go`: change the `BlockWaiting` clear action text per UX.
9. Docs per the plan's Docs section: `docs/proposal.md` (label table, status comment, triage claim filter, Dependencies, approvals-watch text, command center view 2), `docs/site/labels.md`, `index.md`, `troubleshooting.md`, `roles/triage.md`, `getting-started.md`, `command-center.md`. Fix the proposal's status table line about close-out (line ~153). If a docs check test exists, run it.
10. `internal/scanner/stale/stale.go` (lines ~99 and ~113): add `-label:"ard:waiting"` (`labels.Waiting`) to both search queries so a waiting issue is never closed as stale (product requirement, criterion 9). Update `docs/proposal.md`'s stale closer paragraph to match. Add a case to `internal/scanner/stale/stale_test.go`.

### Network inputs

None.

### Test plan

Command: `go build ./... && go test ./...` (check Makefile/CLAUDE.md for the exact target).
- Waiting (GitHub fake, `internal/closeout`): triage `blocked`, one open link #A. Expect `ard:waiting`, no `ard:needs-human`, `:running` removed, no `:done`, exactly one comment ending with the re-triage line, exactly one `triage_blocked` event with `[A]`.
- No links: `blocked` gets `ard:needs-human`, no extra line, no event.
- Read failure: `needs-human` plus the "could not read" line.
- Blocker closed as not planned, cycle, unlinked engineer `prerequisite`: each falls back to `needs-human` with its line.
- Worker `blocked` result unchanged.
- Dry run: label changes appear in the ledger only, no GitHub writes, no event.
- Claim (`internal/triage`): an issue with `ard:waiting` is not claimed for any role.
- Release (`internal/servecmd`): the last blocker closes; the lead is re-requested with `ard:pending`, a non-lead role re-requested, engineer `:done` removed, `ard:approved` cleared, `ard:waiting` removed last. A live read still showing an open blocker, or a failed read, does nothing. An engineer never requested is not requested. Existing gate-waiting tests still pass.
- Dropped blocker: approvals watch comments once, adds `needs-human`, removes `waiting`; gate-waiting is untouched.
- Stale closer (`internal/scanner/stale`): an inactive `ard:waiting` issue is not queried or closed.
- `labels.TriageWaiting` table test; stage board test (Intake, not Waiting on you); docs test if present.

### Risk

Medium. Touches close-out, the triage claim filter, the release hook and the approvals watch, all of which gate issue progress; a bug could re-run roles in a loop or leave issues stuck. No migrations, no protected paths (`.github/` only), no security-sensitive code. Concurrency: the release path uses a live read to avoid a stale mirror. Merge overlap with other open plans editing close-out and `docs/proposal.md`.

### Size

L. About 800-1,300 changed lines including tests and docs. Files: internal/state/events.go, internal/labels/{labels,colors}.go, internal/closeout/{plan,closeout,prepare,comment,wake}.go, internal/costs/rows.go, internal/reaper/{reaper,finish}.go, internal/triage/{loop,candidates}.go, internal/servecmd/{release,serve,reaping}.go, internal/controller/approvals.go, internal/ui/stages.go, internal/snapshot/blocking.go, internal/scanner/stale/stale.go, the docs listed, and their tests.
## Requirements

### Requirements

- A triage role that ends `blocked` on an open in-repo "Blocked by" issue must not ask for a human. The issue waits with `ard:waiting`, and ard re-runs the role when every blocker has closed as completed.
- A human is still asked (`ard:needs-human`) when ard cannot safely wait: no open link, a blocker closed as not planned or duplicate, a cycle, an engineer `prerequisite` that is not linked, or a failed link read. ard never adds a link.
- The stale closer must not close an issue that has `ard:waiting`. Today `ard:needs-human` protects these issues from it, and waiting must not remove that protection. This replaces Implementation step 10 ("keep as is"), and `docs/proposal.md`'s stale closer paragraph is updated to match.

### Acceptance criteria

1. With a GitHub fake, a triage role ending `blocked` on an issue with an open "Blocked by" link leaves it `ard:waiting` without `ard:needs-human`, adds no `:done` for that role, posts exactly one close-out comment ending "ard re-triages this when #A closes." (all open blockers listed), and records exactly one `triage_blocked` event with the blocker numbers.
2. While the issue has `ard:waiting`, no triage role on it is claimed.
3. When the last blocker closes as completed, `ard:waiting` is removed and the blocked role is requested again and runs, with no human action. This holds for the lead (`ard:pending`) and for other triage roles.
4. While any blocker is still open, or if the live blocker read fails, the role is not re-requested.
5. A triage `blocked` result with no open link adds `ard:needs-human`, not `ard:waiting`, and records no `triage_blocked` event.
6. A blocker closed as not planned or duplicate, a cycle, an unlinked engineer `prerequisite` or a failed link read each leads to `ard:needs-human` with the reason in the comment.
7. If a blocker of a triage-waiting issue is later closed as not planned or duplicate, the issue gets `ard:needs-human`, loses `ard:waiting` and gets one comment for that blocker.
8. In dry-run, the label changes are recorded in the ledger only and nothing is written to GitHub.
9. The stale closer does not close or comment on an `ard:waiting` issue that has been inactive longer than `stale.inactive_for`.
10. Worker `blocked` results, `needs-human` results and the release of issues waiting at the worker start behave as before.

### Out of scope

- Skipping triage for split stages before their blockers merge.
- Adding "Blocked by" links, or detecting blockers from prose.
- Releasing issues that are already at `ard:needs-human`.
- New labels, config keys, commands or role-file fields.
