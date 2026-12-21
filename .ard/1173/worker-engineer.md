---
role: engineer
status: done
attempt: 1
---
Moves the triage intake judgement and the fan-in gate off the tick into de-duplicated `Inflight` goroutines (2m timeout, live re-read first), so a tick reads only the mirror and local state. The tick timeout drops from 5m to 30s and the proposal is updated.

## Changes
- `internal/triage/loop.go`: `Loop.goOnce` runs work under a per-key in-flight guard with its own timeout and frees the key on completion, panic or `ErrStopping`. `TickTimeout` is 30s. Added the short-TTL main-SHA cache fields.
- `internal/triage/intake.go`: `sweep(env)` selects from `Mirror.Candidates` and dispatches `triage:intake:<n>`. The goroutine does a live `GetIssue`, drops closed, PR, self-authored, excluded, not-found or no-longer-matching issues, then runs the unchanged judge, label and refuse path.
- `internal/triage/fanin.go`: `fanIn(ctx, env)` dispatches `triage:gate:<n>` running the unchanged `gateIssue`. Errors are logged (`triage.gate_failed`). The `start` wake is sent from the goroutine after a worker label is added. `started` is per goroutine, on its own tick copy.
- `internal/triage/inputs.go`: `mainLookup` uses a 10s main-SHA cache on `Loop` (errors not cached). The cache is dropped while a gate waits for inputs, so a landed input is seen on the next tick.
- `docs/proposal.md`: Triage loop section describes the mirror-only tick and the off-tick goroutines.
- Tests: new `offtick_test.go` (no Reader call from the tick body for label, all and custom intake; held-lock ticks; dedupe; stale-candidate drops; dry-run; no wake without a start). Harness got a fake clock, a warning log sink and locked counters. Existing tests updated for off-tick effects: a sweep-admitted issue is claimed on the next tick, gate errors are logged, SHA TTL cases, wake per gate.

## Testing
- `go test ./internal/triage ./internal/servecmd ./internal/docscheck/...`: pass. `go test -race -count=4 -cpu 1,4 ./internal/triage`: pass.
- `make test`: first run failed in `servecmd` `TestNetworkBounceEndToEnd` because the cached main SHA hid a landed input. Fixed by dropping the cache while the gate waits; rerun passes.
- `make lint`: `gofmt` clean. `go vet ./...` reports a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a file this change does not touch.

## Open issues
- Repo-lock audit found no gap, so there is no code change: `gitx.run`, `executor/local/git.go` and `kube/roleimage.go` use `exec.CommandContext`, `wtlock.acquire` selects on `ctx.Done()`, and `servecmd/triage.go` passes ctx to every fetch and read. `wtlock` tests already cover cancelled contexts.
- Sweep-admitted issues are now claimed one tick later, not in the same tick.
- Other open plans (#1318, #1269, #1319) edit the same files, so rebase conflicts are possible.
