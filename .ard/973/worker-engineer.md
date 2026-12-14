---
role: engineer
status: done
attempt: 1
---
Mirror change events with a wake dispatcher, a stale-mirror claim gate, and an in-memory approvals watch, as the plan describes. This round resolves the merge conflict with main in the proposal.

## Changes
- Mirror events and staleness, the claim gate, the dispatcher, the approvals watch, serve wiring, and the snapshot and UI `claims paused` indicator are unchanged from the earlier rounds.
- docs/proposal.md: resolved the conflict.

## Conflicts
- docs/proposal.md: the conflict was in three adjacent bullets. The command center job page and scanner page bullets take main's newer text. The kill switch bullet keeps this branch's text with the fifth, automatic stale-mirror stop, which is otherwise identical to main's.

## Testing
Ran `go test` for ./internal/docscheck, mirror, controller, servecmd, ui and snapshot: all pass. I did not run `make lint`.

## Open issues
None.
