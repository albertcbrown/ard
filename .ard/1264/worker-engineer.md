---
role: engineer
status: done
attempt: 1
---
Adds a read-only starter drift check: a new `internal/starterdrift` package classifies each `.ard/` file against the built-in starter (current, starter_updated, edited_and_starter_changed, missing, dropped). `ard serve` logs it on startup and when the config SHA changes, `ard setup` shows an info row, and `ard config check` prints a summary. Drift never changes an exit code.

## Changes
- `internal/starterdrift/`: lock handling moved out of initcmd, classifier, version guard, severity rule, and the loaders `CheckFS`, `CheckSnapshot` and `CheckRef`.
- `internal/initcmd/`: lock types now alias the new package, with `ard init` behaviour unchanged.
- `internal/servecmd/`: `driftWatch`, called from `cfgLoader.Load`.
- `internal/setupcmd/`: `StatusInfo` and the `starter` row.
- `internal/configcmd/`: starter summary on stderr.
- `docs/proposal.md`, `docs/layout.md`: the drift states, the `starter.drift` event and the new package.

## Testing
Ran `go test ./internal/setupcmd ./internal/starterdrift`, then gofmt and `go vet` on both; all pass. I did not rerun `make lint test` in this round.
Added in this round:
- `internal/starterdrift/origin_test.go` covers `CheckRef` against a temp git repo, in four cases:
  - lock present: the file reads as starter_updated;
  - lock absent: the file reads as edited;
  - malformed lock: treated as empty, so the file reads as edited;
  - missing ref: returns an error.
- `TestStarterRowFromRef` in `internal/setupcmd/cmd_test.go` covers the `starterRow` path: a missing `origin/main` gives an info row starting "could not check:", and drift gives an info row.

## Review findings
- `internal/starterdrift/origin.go:40` (`CheckRef` untested): fixed. Tests added as listed above. A missing `.ard/ard-init.lock` at the ref is tolerated: `ExportPaths` simply exports nothing for it, and the lock case above passes.
- `internal/starterdrift/drift.go:136` (`TestClassifyReadOnly`, malformed lock): fixed for the malformed lock, which is now tested as empty (`readLock` still ignores `ParseLock`'s warnings). not changed: `TestClassifyReadOnly`, because `Classify` takes only an `fs.FS`, which has no write methods.
- `internal/starterdrift/lock.go:40` (`ParseLock` and `Marshal` coverage): not changed. initcmd's tests cover them.

## Open issues
- `make lint` reports a go vet error on a testdata fixture, `internal/roles/testdata/docs/skips/src/_x.go`. The reviewer saw it too and I did not verify it. This change does not touch that file.
