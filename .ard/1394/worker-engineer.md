---
role: engineer
status: done
attempt: 1
---
Adds the operator event feed: while `ard serve` shows the command center with the local executor, stored controller events, mirror changes and warn/error log records are redacted, neutralised and appended to an untrusted-marked `events.jsonl`, classified into silent, shown and wake tiers. No agent, model call or GitHub call is involved and nothing wakes. The dock pane shows the feed as dim batched lines.

## Changes
- `internal/state/events.go`, `internal/snapshot/events.go`: `AfterID`, `MaxEventID`, `Event.Seq`, `Ring.Since`.
- `internal/config`: `operator.wake` key with validation, default and render.
- `internal/operator` (new): record, tiers, item text, writer, feed with cursor.
- `internal/servecmd`: redactor, start/stop wiring, `operator.not_started`.
- `internal/ui/opfeed.go` and related: dim batched lines per issue; a record up to 30 s before a line's first record now joins it and moves the line's time earlier.
- Docs: `proposal.md`, `site/{configuration,operations,command-center}.md`, `layout.md`.

## Testing
Ran `go test ./internal/ui/`; result checked after the review fix. Added `TestFeedJoinsEarlierRecord` for the mirror-then-stored-event order. Earlier round: full `go test ./...` and `make lint` passed.

## Review findings
- `internal/ui/opfeed.go:86` (blocking): fixed: records within 30 s before the line's first record join it and keep the earlier time; test added.
- `docs/site/command-center.md:115`: fixed: reworded the empty conversation area text.
- `internal/servecmd/serve.go:473` (`ui.operator: off`): not changed: the feed is a controller-side file independent of the pane; a low-severity docs note was not added.
- `internal/servecmd/operator.go:55` (pane backlog after downtime): not changed: low severity, the file keeps every record.

## Open issues
- `make docs-check` could not run here (`mkdocs` missing).
