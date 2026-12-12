---
role: engineer
status: done
attempt: 1
---
Adds a low-disk gate to the job pool. Below 2 GiB free the pool answers a new `disk` verdict to every candidate (no slot, no demand, running jobs untouched); it resumes above 3 GiB. The pause shows in the 'Needs you' list and as status-issue comments.

## Changes
- `internal/hoststat/diskgate.go`: `DiskGate` with hysteresis, 10 s cached reads, minimum free over paths, probe errors keep state, `pool.disk_low` logged once per episode (`pool.disk_resumed` on recovery). Nil-safe.
- `internal/pool`: `DeniedDisk` verdict (appended), `Options.Disk`, check in `Offer` after the budget check.
- `internal/servecmd`: gate built after config load (k8s: `~/.ard` only; local: `~/.ard` and the clone), passed to `adoptPool`; new `disknotice.go` loop posts one status-issue comment per episode start and end through the effect layer (dry-run only records); registered after the budget loop.
- `internal/snapshot`: `ReasonDisk`, `Sources.Disk`, and a `disk-paused` Needs-you item, also under k8s. The UI renders reasons generically, so it needed no change.
- `docs/proposal.md`: pool section paragraph.

## Testing
`go test` for servecmd, hoststat, pool, snapshot, ui and docscheck: all pass. Added tests: gate table (below, at and above each threshold, hysteresis, recovery, second episode, log once per episode, multi-path, cache, probe error, nil gate); pool `DeniedDisk`; snapshot item and reason; notice loop once per episode. `TestDefaultLoopsIncludeTheScannersLoop` was updated for the new loop (16 loops).

## Open issues
- The notice loop's state is in memory, so a restart mid-episode posts the "disk low" comment once more (as the plan allows).
- I did not run `make lint`; `go vet` and gofmt are clean on the changed packages.
- The existing `disk-low` (crit) item stays alongside `disk-paused`.
