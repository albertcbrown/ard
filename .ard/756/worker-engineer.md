---
role: engineer
status: done
attempt: 1
---
Makes ard honour GitHub's native "Blocked by" dependencies at the triage start gate: an issue with open blockers gets `ard:waiting` and one comment, takes no slot, and is released when its blockers close. This round adds the missing UI and snapshot part, so the command center shows the waiting state and each blocker's state.

## Changes
- Triage gate, GitHub reader and fake, `ard:waiting` label, approvals-watch release, digest line and docs: unchanged from the earlier rounds.
- `internal/snapshot`: a `waiting` blocking reason (glossary now has 12 entries), a `Blocker` type, `IssueCache.SetBlockers` (capped at 20 per issue), and `OpenIssue.Blockers`. The block text reads `waiting #741,#745` and lists only open or unreadable blockers.
- `internal/servecmd/snapshot.go`: the caching reader records `BlockedBy` results in the cache, so the UI needs no extra API call.
- `internal/ui`: the dashboard and view 2 show `waiting #741,#745` as a waiting item. The detail page shows `~ WAITING` and a "Blocked by:" list with each blocker's state and close reason. The help goldens are regenerated for the new glossary line.

## Testing
Ran `go test` for snapshot, ui, servecmd and triage: all pass. Added tests for the waiting reason, the status text, the cache blockers and the dashboard row with the detail blocker list. `make lint` was not rerun; it failed earlier on a test-data parse error that is not part of this change.

## Review findings
- internal/triage/deps.go:78 (UI and snapshot missing): fixed, see Changes.
- internal/triage/deps.go:79 (actor check): not changed. It is non-blocking. The documented gap stays, because the plan allows it when the timeline does not expose the actor.
- internal/triage/deps.go:128 (comment posted fresh, not updated in place): not changed. It is non-blocking and the docs already say so.

## Open issues
- The blocker list in the UI is filled only after the triage gate has read the issue's blockers in this process. Right after a restart it is empty until the next triage tick, but the `waiting` status still shows from the label.
