---
role: eng-review
status: done
attempt: 3
verdict: changes
findings:
  - file: "internal/servecmd/starterdrift.go"
    line: 478
    severity: high
    blocking: true
    message: |
      `ard serve` classifies without the lock, so its states and version guard are wrong.
      `CheckSnapshot` reads `res.Repo`, the snapshot configsrc exports with `config.SourcePaths()` (internal/configsrc/configsrc.go:200). That list omits `.ard/ard-init.lock`, so `readLock` always returns an empty lock. Every drifted file then reads `edited_and_starter_changed`, `starter_updated` is never reported, and the `binary older` guard never fires. The logged per-state counts mislead and an old binary can suggest a downgrade, which the issue forbids. `CheckRef` exports `LockPath` explicitly, so setup and config check are right.
      Fix: export `ard-init.lock` into the snapshot (or read it at `res.SHA` through git), and add a serve test whose snapshot holds a lock and expects `starter_updated` and the guard. The current serve tests use a lock-less snapshot, so they cannot catch this.
  - file: "internal/starterdrift/origin.go"
    line: 15
    severity: low
    message: |
      readLock drops ParseLock's warnings, so a malformed lock silently reads as empty. Carried over from the previous round; consider surfacing it later.
---
Changes are needed: `ard serve` never sees `.ard/ard-init.lock` in its config snapshot, so it reports the wrong states and never applies the version guard. Setup and config check read the lock correctly. Tests, vet and gofmt pass.

## Checks
- Lint: `make lint` runs `go vet ./...` and `gofmt -l .`. I ran vet on the changed packages and gofmt on `internal`. gofmt was clean. vet reported only a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a fixture this change does not touch.
- Tests: `go test -cover` passes for starterdrift (84.0%), setupcmd (84.8%), servecmd (80.4%), configcmd (90.7%) and initcmd (85.2%).
- Diff coverage: the serve path is executed, but only with a snapshot that has no lock, which hides the bug above.

## Previous findings
- internal/starterdrift/origin.go (readLock ignores ParseLock warnings): still present (low, non-blocking)
