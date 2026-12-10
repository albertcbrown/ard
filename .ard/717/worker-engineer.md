---
role: engineer
status: done
attempt: 1
---
The triage gate now wakes the workers loop right after it adds a worker label, so a started issue no longer waits for the next 5-minute poll. It wakes once per tick, and does nothing when no wake is set or in dry-run.

## Changes
- `internal/controller/approvals.go`: new wake reason `WakeStart = "start"`.
- `internal/triage/loop.go`, `fanin.go`: `Deps.Wake` callback and a per-tick `started` flag. `fanIn` calls `Wake("start", "workers")` once if a label was added. Holds and dry-run return before the label is added, so they never set the flag.
- `internal/servecmd/triage.go`: wires `Wake: w.wakeLoops`.
- `docs/proposal.md`: hand-offs paragraph mentions the new wake.
- Triage tests and harness: a recording `Wake`.

## Testing
`go test` for internal/triage, internal/servecmd and internal/controller passes. New tests: two ready issues in one tick give exactly one `start:workers` wake, and a gate held for missing approval does not wake. Existing tests leave `Wake` nil, so they cover the nil case.

## Open issues
- `make lint` reports a gofmt parse error in `internal/roles/testdata/docs/skips/src/_x.go`. I did not touch that file. I did not run the full `make test`.
- No dedicated dry-run wake test; the dry-run path returns before `gateReady`, as the plan describes.
