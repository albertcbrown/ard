---
role: engineer
status: done
attempt: 1
---
Part (a) of the mirror-only triage tick: mirror items now carry creation time, the GitHub identity is cached and resolved off the tick, `Tick` returns early on an unloaded mirror, and `enabledAt` reads the mirror instead of searching GitHub.

## Changes
- `internal/mirror/mirror.go`: `Item.CreatedAt` (set in `fromIssue`), new `Item.Issue()` and `Mirror.All()` (open and closed issues, no PRs, sorted, copies).
- `internal/mirror/mirrortest`: `Live.All()`.
- `internal/triage/loop.go`: `Mirror.All` in the interface, `Deps.Self`, cached `self` and `identityPending` under `l.mu`. `Tick` checks `Loaded()` (nil mirror counts as unloaded) right after the config, lead and credential checks. It no longer calls `Reader.Identity`. With no cached login it starts one deduped `triage:identity` job (30s timeout), offers nothing and returns nil. The job wakes the loop on success.
- `internal/triage/intake.go`: `enabledAt` takes the max of CreatedAt/UpdatedAt over `Mirror.All()`; the meta logic is unchanged.
- `internal/servecmd`: `wiring.selfLogin` is set by the status-issue start-up step and passed as `Deps.Self` when known.
- Tests: `Self` set in the triage harness and the servecmd e2e tests.

## Testing
- `go test ./internal/triage ./internal/mirror/... ./internal/servecmd ./internal/controller`: all pass.
- New: `TestItemIssueRoundTrip`, `TestAll`, `TestTickStaleOrUnloadedMirror`, and `TestIdentityResolvedOnce` (resolved once, known `Self` makes no call, failure retries).
- `make lint` stops at `go vet` on `internal/roles/testdata/docs/skips/src/_x.go` (a syntax error in a test fixture, unrelated to this change); I did not run the rest of the lint or the full `make test`.

## Open issues
- The stale-mirror scheduler case is already covered by `TestStalePausesClaims` (claim loops get no ticks while stale), so I added no scheduler test.
- The existing `TestEnabledAt` cases pass unchanged because the harness mirror is built from the same fake issues. I added no separate `enabledAt` cases.
- Servecmd passes `Self` only if the login is already known when the loop is built; otherwise the first tick resolves it off-tick.
