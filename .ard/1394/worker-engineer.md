---
role: engineer
status: done
attempt: 1
---
Adds the operator event feed: while `ard serve` shows the command center with the local executor, stored controller events, mirror changes and warn/error log records are redacted, neutralised and appended to an untrusted-marked `events.jsonl`, classified into silent, shown and wake tiers. No agent, model call or GitHub call is involved and nothing wakes. The dock pane (already on main) shows the feed as dim batched lines.

## Changes
- `internal/state/events.go`: `EventFilter.AfterID` and `Store.MaxEventID`.
- `internal/snapshot/events.go`: `Event.Seq` (assigned in `Ring.Append`) and `Ring.Since`.
- `internal/config`: `operator.wake` (default `[failure, needs_human]`, null takes the default, `[]` valid, duplicates counted once, the four error messages), `Keys()`, resolved render and golden.
- `internal/operator` (new): record, `Classify`, item text, `Writer` (0700/0600, partial-line drop, 5 MiB rotation, one kept) and `Feed` (cursor in meta `operator.events_cursor`, append before `SetMeta`, start cursor from max of meta and file clamped to the database maximum, non-blocking mirror channel, ring `Seq` tracking that skips `operator.` messages, withheld records, `operator.feed_error` logged once per op).
- `internal/servecmd/operator.go`, `serve.go`, `ui.go`, `scannerinfo.go`, `agentlog.go`: redactor (env secrets, GitHub token, host paths, PII), start only with command center and local executor (else `operator.not_started`), stop and wait before the store closes, record channel to the pane.
- `internal/ui/opfeed.go`, `model.go`, `operator.go`: dim lines batched per issue within 30 s, `×N`, at most 3 items then `+N more`, ASCII fallbacks, hanging indent, text through `Clean`.
- Docs: `docs/proposal.md`, `docs/site/{configuration,operations,command-center}.md`, `docs/layout.md`.

## Testing
`go test ./...` and `make lint` pass (includes `internal/docscheck`). `go test -race` on `internal/operator` and the new servecmd tests pass. New tests: restart with no duplicate or gap, crash between append and `SetMeta`, first start, cursor above database max, partial last line, planted secret, `@mention` and `Fixes #N` redaction with 0600 and untrusted checks, withheld records, tier table, item text, rotation, mirror drop, ring prefix skip, config cases, `AfterID`/`MaxEventID`, `Ring.Since`, servecmd start and not-start, UI batching and wrapping.

## Open issues
- `make docs-check` could not run here (`mkdocs` is not installed).
- Without a persona the dock shows its `ard init` hint, so feed lines show only once a persona exists (as the plan says). The dock has no scrolling or "N new" behaviour yet, so the pane shows the newest lines that fit.
- Model credentials are covered through the environment-secret scan, not as a separate source.
