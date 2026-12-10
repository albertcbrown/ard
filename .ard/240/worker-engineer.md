---
role: engineer
status: done
attempt: 1
---
Adds a `limits` controller loop that posts one pause and one resume comment per limits episode on the status issue, plus a one-time no-signal warning. It also adds `PostOnceSince`, a `limits_notice` event kind, a persisted missed-reading counter and the episode summary. It never claims a job and is restart-safe through events plus comment markers.

## Changes
- `internal/agentjob/job.go`: `PostOnceSince` (bounded marker scan); `PostOnce` uses it.
- `internal/state/events.go`: `EventLimitsNotice`.
- `internal/limits/`: missed-reading counter, `Summarize`/`Summary`, `GateResult.Window`.
- `internal/limits/notify/`: the loop and its tests.
- `internal/servecmd/`: `limitsnotify.go`, registration in `serve.go`, miss counting in `observe.go`, loop-count test.
- `docs/proposal.md`, `docs/layout.md`: documentation.

## Testing
`go test ./internal/agentjob ./internal/limits/... ./internal/servecmd ./internal/state` passes; `go vet` is clean. New tests: unavailable gate with an open episode, new episode while one is open, and a reason change inside an episode.

## Review findings
- `limitsnotify.go:16` (unavailable book): fixed. `Gate` has `Ready() error`; `Tick` logs and returns before touching events or comments. Tested.
- `notify.go:149` (different episode): fixed. The open episode is closed with a resume comment, then the new pause is posted; a failed post retries both next tick. A `Reason` change inside one episode now logs `limits.escalated`; the reason is stored in the pause event. Tested.
- `limitsnotify.go:48` (nil `WeeklyByDay`): fixed. The fallback policy fills all seven days with 101.
- `summary.go:14` (episode format): not changed. The format is `<window>:<unix>`, deliberately: it is already used by markers, events and tests, and the plan's `@` is only a spelling. The plan should be read as `:`.
- Also fixed a duplicated marker line in comments, because the renderers repeated the marker that `PostOnceSince` already prepends.

## Open issues
- `make lint` reports an existing parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a testdata file this change does not touch.
