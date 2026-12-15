---
role: engineer
status: done
attempt: 1
---
Replaces the merger's update-everything, merge-whichever-is-green-first behaviour with a serial merge queue: only the head PR (or the first `merge.queue_depth`) is updated, only the head merges, and a head stuck on pending checks past `merge.head_timeout` goes to the back of its priority level.

## Changes
- `internal/config`: new `merge.queue_depth` (default 1, at least 1) and `merge.head_timeout` (default 30m, at least 5m) in raw, defaults, types, keys, render and the golden file. `merge.max_updates_per_tick` stays as a deprecated alias (used only when `queue_depth` is unset; `Merge.DeprecatedQueueKey` records it).
- `internal/merger` (`loop.go`, `merge.go`): PRs that pass the review and conflict gates are enqueued in a stable order (priority, then ready order, then PR number; a head with CI running is not pre-empted). Positions at or past the depth skip with `queued` and are not updated; only position 0 merges; later green PRs log `merge.waiting_queue`. Red checks, a conflict, protected paths without approval, or a claimed job take a PR out of the queue. Remaining PRs still take their place in the queue after a merge ends the tick. Head clock and `merge.head_timeout` WARN, `merge.queued` position logs, one-time `merge.deprecated_key` warning. `doc.go` updated.
- `internal/controller/outcome.go`: `TickOutcome.Queue` and `SetQueue`.
- `internal/snapshot/open.go`, `internal/ui/detail.go`: `OpenIssue.QueuePos`; the issue detail status line shows `merge queue #N` (`#1 (head)`).
- Docs: `docs/proposal.md` (merger section, config example), `docs/site/configuration.md`, `docs/site/command-center.md`.

## Testing
`go test ./internal/merger ./internal/config ./internal/snapshot ./internal/ui ./internal/controller ./cmd/...` all pass. New `internal/merger/queue_test.go`: strict order, head fails CI, head conflict, P0 (with and without a running head), depth 2, dry-run, position logging, stable order, head timeout (moves back, new SHA resets, green before limit). Replaced the old update-cap tests with queue-depth tests, updated the dry-run merge test (one would_merge), replaced the config max-updates test with `TestLoadQueueDepth` and `TestLoadHeadTimeout` and added error cases; added snapshot and UI tests.

## Open issues
- `make lint test` timed out in my sandbox, so I ran the package tests and golangci-lint on the touched packages instead. Lint reports only pre-existing findings (unused symbols, staticcheck QF1002) in files I did not change, except none in the new code.
- The queue position is shown in the issue detail only, not in the list rows or a separate PR view.
- A transient error on a PR before it is enqueued (fetch failure, moved head) does not hold its place in the queue.
- The deprecation notice is a merger log line (`merge.deprecated_key`), not a config-load warning, as the config loader has no warning channel.
