---
role: engineer
status: done
attempt: 1
---
Adds an `n` key to the command center: on a scanner row it asks, then forces that scanner to run on the next scanners tick through a one-shot set in the scanner loop. On a loop row it wakes that loop at once. The Next tick box now lists one row per scanner.

## Changes
- Scanner loop: `Force` and a one-shot forced set that `Tick` takes and clears. Forced scanners run even when not due, and every other gate still applies. Logs `scanner.forced`.
- Snapshot: a `Scanners` view with last run and next due.
- servecmd: a `runNow` function (scanner and loop kinds) wired into the UI like `approve`.
- UI: `n` key, confirm prompt, selectable Next tick rows, view 4 support, help and footer text, golden frames.
- `docs/proposal.md`: the key and the forced-run semantics.
- This round: a scanner loop test for the limits gate on a forced agent scanner.

## Testing
Ran `go test . -run Force` in `internal/scanner`: passes. The new `TestForceLimitedStillHolds` seeds a recent run, forces an agent scanner whose engine returns a usage-limit stop, and asserts that the run was tried once, nothing was recorded, and the force was consumed on the next tick. I did not rerun the full suite or `make lint` this round; the only change is the added test.

## Review findings
- `internal/scanner/loop_test.go:417` (missing limits test): fixed. Added `TestForceLimitedStillHolds`.

## Open issues
None.
