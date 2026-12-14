---
role: engineer
status: done
attempt: 1
---
Adds a write-through decorator around the live effects: after GitHub accepts a label add or remove, a state change or `AddBlockedBy`, the same change is applied to the mirror. The mirror also ignores polls with the same or older `updated_at`, so a poll cannot revert ard's write.

## Changes
- `internal/effects/mirrored.go` (new): `WithMirror`, `Mirrored`, `MirrorSink`, and a nil `ChangeHook` with a `Change` type for part 4. Dry-run effects (or a nil sink) are returned unwrapped. A failed GitHub call changes nothing. Title and body edits are not mirrored.
- `internal/mirror/mirror.go`: `upsert` skips same or older `updated_at`; new `AddLabels`, `RemoveLabel`, `SetState`, `AddBlocker`, `SetUpdatedAt`.
- `internal/servecmd/serve.go`: `d.Effects` is wrapped where the mirror is created, so the loops, UI and poller share one mirror.
- `docs/proposal.md`: write-through paragraph in the issue mirror section.
- Tests: `internal/mirror/mirror_test.go`, `internal/effects/mirrored_test.go` (new).

## Testing
Ran `go test` for `internal/mirror`, `internal/effects/...` (including archtest), `internal/servecmd`, `internal/docscheck`, `internal/ui/...` and `internal/controller/...`; all pass. `go vet` and `gofmt -l` are clean on the changed packages. Tests cover success, failure, dry-run, title/body-only edits, the hook, synthetic numbers, and a poll with the same, older or newer data after a write.

## Open issues
- The full `go test ./...` timed out in my first run (2 min limit), so I ran the affected packages instead.
- GitHub writer methods return no `updated_at`, so it is kept as is; the next delta poll reconciles.
- No separate servecmd snapshot test was added; the snapshot reads the same mirror items the tests check.
- Poll ordering is tested at the mirror level (`Apply` and `Replace`), not through a `Poller` with a fake reader.
