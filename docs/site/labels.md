# Labels and issue states

ard keeps all of its state in GitHub labels. This page lists every label, explains how dependencies ("Blocked by") hold an issue back, maps the status words the [command center](command-center.md) shows to labels, and says how you move an issue on.

## The label catalogue

`ard labels sync` creates all of these in your repository. It never deletes a label. `ard setup` creates them too. If you set a custom `intake.label`, both commands create it as well.

### Labels outside the role grammar

| Label | Set by | Meaning |
| --- | --- | --- |
| `ard:pending` | Scanner or human | Ready for triage: the lead's request label. Removed when the lead finishes, so it means "not yet triaged". |
| `ard:approved` | Human | Your go-ahead before a worker starts. It counts only when a collaborator with triage permission or higher added it after triage finished. An older approval is ignored: remove and re-add the label. |
| `ard:waiting` | Controller | A triage role or the worker start is waiting on an open issue. See [Blocked by](#blocked-by). |
| `ard:needs-human` | Controller, from an agent's result, a scanner, the merger or the PR watch | An agent or a gate stopped and automation on the issue stops until you clear it. |
| `ard:needs-approval` | Merger | The pull request touches a protected path. It merges after a write-access human approves its head with a GitHub review. |
| `ard:hold` | Human | ard ignores the issue or pull request entirely. |
| `ard:executor:failed` | Reaper or close-out | A job died or ran over time. Its worktree and log are kept for 24 hours. |
| `ard:tests:failed` | Worker close-out | The worker could not get tests green. Set on the issue and the pull request, cleared by a green run. |
| `ard:keep` | Human | Keeps a failed job's worktree and log past 24 hours. |
| `ard:pause` | Human | On the pinned status issue: stops all new claims. |
| `ard:p0`, `ard:p1`, `ard:p2`, `ard:p3` | Human only | Priority, `p0` highest. ard never sets one. An issue with no priority label counts as `p2`, and with several it counts as the highest. |

### Role labels

| Label | Set by | Meaning |
| --- | --- | --- |
| `ard:triage:<role>`, `ard:worker:<role>`, `ard:review:<role>` | Controller, or a human | That role is requested. |
| `ard:<stage>:<role>:running` | Controller on claim | A job holds the work. |
| `ard:<stage>:<role>:done` | Controller on close-out | The role finished. Its output is in `.ard/<issue#>/`. |
| `ard:review:<role>:changes` | Controller on close-out | The reviewer found blocking problems and sent the pull request back to the worker. |
| `ard:scanner:<name>` | Scanner | Which scanner filed the issue. |

## Blocked by

An issue can wait for other issues. Two cases wait: a triage role ends `blocked` while the issue has an open link, or a finished plan waits for the worker start.

ard reads GitHub's native **Blocked by** field. While any blocker is open, ard adds `ard:waiting` and posts one comment naming the open blockers. It posts a new comment only when that set changes.

The approvals watch runs every minute by default (`intervals.approvals`). When every blocker has closed as completed, it removes `ard:waiting` and re-plans the issue. The new plan needs a fresh `ard:approved`.

A **triage-waiting** issue (a triage role ended `blocked`) pauses its triage. When every blocker closes as completed, ard re-runs the blocked role; no human action is needed. `ard:approved`, if present, is cleared, and a fresh one is needed after triage finishes. A triage `blocked` with no open link, or with a prerequisite that is not linked, gets `ard:needs-human`. After you remove the last link, remove `ard:waiting` yourself. If a blocker of a triage-waiting issue closes as not planned or as a duplicate, ard adds `ard:needs-human`; remove that blocker from "Blocked by" and remove `ard:needs-human`, and triage runs again.

Two cases give `ard:needs-human` instead, with a comment naming the cause: a blocker closed as not planned or as a duplicate, and a dependency cycle. The gate also adds it when a [`triage.needs_human` rule](configuration.md#triage-escalation) matches the plan's size, risk or areas.

ard also adds links itself. The triage engineer can suggest a blocker, and ard links two issues whose plans name the same file. A comment lists each link it adds. If a link is wrong, remove it in the issue's sidebar: ard does not add a link you removed. An issue never gets more than five blockers from ard.

## Status words

The issue list (view 6 of the command center) shows one status word per issue. When several labels apply, the first match in this order wins:

| Status | When | Labels |
| --- | --- | --- |
| `running` | A job of the issue is running now | `:running` role label |
| `failed` | The latest job failed and nothing retried it | `ard:executor:failed` |
| `needs-you` | Only a person can move it on | `ard:needs-human`, `ard:needs-approval`, or a plan awaiting approval |
| `held` | You put it on hold | `ard:hold` |
| `waiting` | Blocked by an open issue | `ard:waiting` |
| `pending` | Queued for triage | `ard:pending` |
| `-` | None of the above | |

A closed issue shows `done` when it closed as completed and ard worked on it, and `closed` otherwise.

### Row marks

The stage board and Calm view put a mark in front of an issue:

| Mark | Meaning |
| --- | --- |
| `!` | Blocked: it needs a human (`needs-human`, `failed`) |
| `?` | Needs approval: a plan or a protected-path pull request |
| `~` | Waiting, held or queued |
| `●` | A job is running |
| `+` | Done |

On terminals that cannot draw `●`, the view falls back to ASCII.

## Moving an issue on

You can do each of these in the command center or by editing labels in GitHub. The default keys are in [Keys and remapping](keys.md).

| To | Command center | GitHub |
| --- | --- | --- |
| Approve a plan | `a`: asks to confirm, then adds `ard:approved` using your own `gh` login | Add `ard:approved` |
| Retry a failed job | `t`: removes `ard:executor:failed` | Remove `ard:executor:failed` |
| Clear a stop for a human | `h`: toggles `ard:needs-human` on the issue | Fix the cause, then remove `ard:needs-human` |
| Hold an issue | `H`: toggles `ard:hold` | Add `ard:hold`; remove it to release |

Removing `ard:executor:failed` starts a new job at attempt 1. The App itself never adds `ard:approved`.

### Hand-off between workers

When several workers run in order (see [Worker order](configuration.md#worker-order)), a worker's close-out hands the issue to the next worker through the same labels:

| Moment | Labels added or removed |
| --- | --- |
| Gate starts | `+ard:worker:test-engineer` (first role only) |
| Stage 1 claimed | `+ard:worker:test-engineer:running` |
| Stage 1 closes | `+ard:worker:test-engineer:done`, `+ard:worker:engineer`, `-ard:worker:test-engineer:running`; no pull request |
| Stage 2 claimed | `+ard:worker:engineer:running` |
| Stage 2 closes | `+ard:worker:engineer:done`, `-ard:worker:engineer:running`; draft pull request, `ard:review:*` on the pull request |

One approval covers every stage; there is nothing to click between them. A stage that ends needs-human or failed hands off nothing, and you clear or retry it as usual. If you add `ard:worker:<role>` by hand for a role in the sequence, the sequence starts there and the earlier workers are skipped. For a role outside the sequence, only that role runs.
