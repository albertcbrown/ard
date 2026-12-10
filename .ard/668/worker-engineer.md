---
role: engineer
status: done
attempt: 1
---
Adds the controller-side data behind the command center: a bounded open-issues cache, a blocking reason with its clearing action per issue, an idle reason derived from each claiming loop's last tick, and the "needs you" items. The help screen gets the blocking-reason glossary. No GitHub call is added and `internal/ui` still does not import `internal/github`.

## Changes
- `internal/controller/outcome.go`: `TickOutcome`, optional `OutcomeReporter`, a mutex-guarded `OutcomeRecorder` and `Controller.Outcomes()`. `TickInfo` gains `Next` (next scheduled tick).
- Worker, triage, reviewer and merger loops: record candidates, claims and fixed skip reasons per tick (`Outcome()`); the merger also records `checks_pending` and `needs_approval`.
- `internal/state/jobs.go`: read-only `RecentJobs` for per-issue timelines.
- `internal/snapshot`: `issues.go` (cache, cap 200, titles cut to 200 runes, one-hour expiry, "as of"), `blocking.go` (11 reasons, glossary, timeline with attempt, cause, retry_of, cost, last close-out), `idle.go` (the ten idle reasons in spec order), `open.go` (fills `Open`, `PRHolds`, `Idle`, `NeedsYou`; the host_untrusted warning is sticky and shown once).
- `internal/servecmd`: `cachingReader` fills the cache from the loops' existing searches; the cache is passed to the snapshot sources.
- `internal/ui/view.go`: idle line when nothing runs, "Needs you" section, blocked open issues on large screens (titles through `Clean`), glossary in help; 160x50 golden updated.

## Testing
`go test` passed for ui, servecmd, worker, triage, reviewer, merger, snapshot, state, and controller with `-race`. `go vet` reports only a parse error in an existing roles testdata file. Added fixture tests for every blocking reason and every idle reason (plus precedence), cache bound and expiry, `Take` integration, `Outcomes()` including a race test, the caching reader, UI cleaning, glossary and no-GitHub-import.

## Open issues
- "Last close-out comment" comes from the job record (phase and fail reason), not the GitHub comment text, because the UI must not call GitHub.
- The cache holds only issues the loops' searches return (guarded issues such as `ard:hold` appear only when some search includes them), and entries expire after an hour. Needs-approval PRs and checks/review holds come from the merger's and reviewers' last tick, keyed by PR number.
- Serial mode is read as `max_pods` of 1 with slot demand waiting; the diff-guard hold is recognised by a fail reason starting with "diff guard". A maintainer should check this wording and mapping.
- Per-loop `Outcome()` has only compile-time assertions; the recorder is tested in the controller package.
- The full-screen help from the sibling slice had not landed, so the glossary is in the existing help block.
