---
role: engineer
status: done
attempt: 1
---
Adds a `limits` notice loop that posts one pause and one resume comment per usage-limit episode on the status issue, restart-safe through `limits_notice` events plus comment markers, and a one-time warning when OAuth agent steps carry no usage reading. Per the owner's decision, CLAUDE.md is not touched; the layout line is in docs/layout.md.

## Changes
- `internal/agentjob/job.go`: `PostOnceSince`; `PostOnce` now calls it with a zero time.
- `internal/state/events.go`: `EventLimitsNotice`.
- `internal/limits`: persisted missed-reading counter (`Missed`, `MissedCount`; `Observe` with readings resets it); `GateResult` gains `Window` and `ResetsAt`; new `summary.go` (`Summarize`, `Summary.Text`).
- `internal/limits/notify` (new): the loop, `Claims()` false, fixed-template comments with no agent text and no `@`. Episode key is `<window>:<reset unix>` (a colon, so the marker has no `@`).
- `internal/servecmd`: `limitsnotify.go`, registration after `budget`, `limits` in `knownLoops`, `observe.go` counts an OAuth step with no windows.
- Docs: `docs/proposal.md` (kill switch and limits paragraph), `docs/layout.md`.

## Testing
`go test` on agentjob, limits/..., state, servecmd and the effects archtest: all pass. New tests cover `PostOnceSince`, the counter, summaries (escalation, weekly day rollover, stale readings), and the loop (one pause and resume per episode, restart, missing event or comment, escalation logging, post errors, no-signal once, hostile names, dry-run ledger, `Claims`). Loop-count and `knownLoops` tests updated. `make lint` stops at a `go vet` parse error in a testdata file under internal/roles that this change does not touch.

## Open issues
- Inside one continuous denial an open episode is kept even if another window takes over (logged as `limits.escalated`), so there is one pause and one resume per pause.
- If the event exists but the comment was deleted, it is not reposted (the event is the record).
- The no-signal threshold of 3 is the plan's proposal; the comment wording needs the owner's review.
