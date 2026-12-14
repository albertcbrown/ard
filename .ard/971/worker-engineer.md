---
role: engineer
status: done
attempt: 1
---
Adds an in-memory issue and PR mirror with a leader-only poller (delta polls plus a full resync at start and every 30 minutes), and moves the command center onto it. The old issue cache, `cachingReader`, the `issues` loop and the 200-issue cap are removed. Every view now shows a coloured "as of" stamp, and issue views show `loading…` until the first listing.

## Changes
- `internal/mirror` (new): `Mirror` store (16 KB body cut on a rune boundary, closed items kept 7 days, copies on read, last poll and loaded flags, counters) and `Poller`. The poller follows the fixed-W and 60 s overlap rules, sends the ETag, dedupes by `updated_at`, and reads blocked-by only for new or changed issues. Its resync drops items that are gone (not found) or transferred (301) and keeps an item on any other error.
- `internal/config`: `intervals.mirror` (default 30s, floor 5s). `intervals.issues` is still accepted and ignored, and sets `Resolved.IssuesIntervalDeprecated`. `internal/servecmd/cfgloader.go` logs `config.deprecated_key` once.
- `internal/controller`: optional `IntervalFloorer` so the mirror loop can poll below the 1m clamp.
- `internal/servecmd`: new `mirror.go` loop (`Claims()` false, floor 5s) replaces `issues.go`. `cachingReader` is deleted and `related.go`, `scannerinfo.go`, `serve.go` and `snapshot.go` read the mirror. `knownLoops` and `ServeLoopNames` list `mirror`.
- `internal/snapshot`: `Sources.Mirror` (`MirrorSource`), `IssuesLoaded` and `MirrorInterval`. `OpenAsOf` is the last successful poll. `IssueCache` and `ClosedCap` are gone.
- `internal/ui`: `asof.go` puts a stamp in row 2 of every view (yellow past 2×, red past 3× the interval, hidden below 40 columns). `loading…` replaces empty issue lists, `R` wakes the `mirror` loop, and the old view 6 refresh label is removed.
- Docs: `proposal.md`, `layout.md`, `site/configuration.md`, `site/operations.md`. Goldens regenerated (stamp row only).

## Testing
`make lint test`: passes. `go test -race ./internal/mirror` passes. Added tests for the mirror store, the poller (delta, dedupe, 304, W fixed, resync, delete, transfer, error keeps the item, blockers, delta error), the scheduler floor, config (mirror floor, deprecated key), the mirror loop (250 issues, no cap), and the as-of colours, widths and loading states in the UI. Removed the old `IssueCache`, `cachingReader` and issues-loop tests.

## Open issues
- `Item.HeadSHA` and `Draft` are fields only; filling them is part 6. `CachedIssue.PR` is no longer cached, because the old cache never set it in production either.
- Snapshot tests use a small helper (`mirror_helper_test.go`) that builds a mirror from `CachedIssue` values.
- Other open issues touch `docs/proposal.md`, `internal/ui` and `internal/servecmd/snapshot.go`, so expect rebase conflicts.
