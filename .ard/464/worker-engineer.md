---
role: engineer
status: done
attempt: 1
---
`ard init` now records the starter hash for files already identical to the starter (not the create-if-absent context docs), and writes the lock when only those entries are new, in both local and `--pr` modes. Without this, the first starter change made every such file count as edited.

## Changes
- `internal/initcmd/lock.go`: `withLock` also records `unchanged` non-context files; new `Lock.sameFiles` compares files only, so a version bump alone writes nothing.
- `internal/initcmd/initcmd.go`, `local.go`: write the lock when `len(toWrite) > 0` or the lock's files would change; `--pr` prints a "recording N unchanged starter files" line for a lock-only write.
- Tests: `TestWithLock` extended, new `TestWithLockSameFiles`, `TestInitLockUnchangedNoLock`, `TestInitLockUnchangedSkipsEdited`, `TestLocalRecordsUnchangedFilesWithoutLock` (including dry-run and rerun); `TestInitNothingToPropose` now seeds a complete lock.
- Docs: `docs/site/getting-started.md` and `docs/proposal.md` describe the new lock content.

## Testing
`go test ./internal/...` passes, and `gofmt` and `go vet` are clean on `internal/initcmd`. `go test ./...` timed out at 2 minutes in the first run, so I ran only `./internal/...` after it.

## Open issues
- User-visible: init may now write a lock or open a lock-only PR where it used to report nothing to do. A maintainer should confirm this.
- Context docs that init creates are still locked, as before. Only unchanged context docs are skipped.
