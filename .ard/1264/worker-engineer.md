---
role: engineer
status: done
attempt: 1
---
Adds a read-only starter drift check: a new `internal/starterdrift` package classifies each `.ard/` starter file (current, starter_updated, edited_and_starter_changed, missing, dropped), applies a version guard against `.ard/ard-init.lock`, and reports it from `ard serve`, `ard setup` (info row, never changes the exit code) and `ard config check`.

## Changes
- `internal/starterdrift/`: lock parsing moved from initcmd, classifier, severity rule, summary, and the `CheckRef`/`CheckSnapshot` loaders.
- `internal/initcmd/`: aliases onto the moved lock code; behaviour unchanged.
- `internal/servecmd/`: `driftWatch` logs a `starter.drift` event when the config SHA changes; wired from `cfgLoader.Load`.
- `internal/setupcmd/`: `starter` info row; `internal/configcmd/`: stderr summary line.
- `internal/configsrc/configsrc.go`: the config snapshot now also exports `.ard/ard-init.lock` (this round's fix), so the serve check sees the lock.
- `docs/proposal.md`, `docs/layout.md`: documentation.

## Testing
Ran `go test` for configsrc, servecmd and starterdrift: all pass. gofmt is clean on changed files. Added `TestSnapshotIncludesStarterLock` in configsrc, which checks the snapshot holds the lock. The earlier tests cover the rest.

## Review findings
- `internal/starterdrift/starterdrift.go` (serve snapshot lacked the lock, blocking): fixed. `configsrc.publish` exports `config.SourcePaths()` plus `starterdrift.LockPath`, so `CheckSnapshot` reads the real lock. A missing lock is still tolerated.
- `internal/starterdrift/origin.go:15` (readLock drops ParseLock warnings, low): not changed; non-blocking, and a malformed lock safely reads as empty.

## Open issues
- `go vet` reports a parse error in the fixture `internal/roles/testdata/docs/skips/src/_x.go`, which this change does not touch.
- No serve-level test uses a snapshot that contains a lock; the configsrc test covers the export and the starterdrift tests cover classification with a lock.
