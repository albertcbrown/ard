# Plan for #1171

## Implementation

### Steps
Refreshed against main at 1ecd634 (plan still valid): `mirror.Item` has no `CreatedAt`; `Tick` (`internal/triage/loop.go`) calls `Reader.Identity` and checks `Mirror.Loaded()` only in `candidates` (`candidates.go`) and `fanin.go`; `enabledAt` (`intake.go`) calls `Reader.SearchIssues`. Keep to part (a); do not touch candidates, sweep or fan-in logic (#1172, #1173).

1. `internal/mirror/mirror.go`: add `CreatedAt time.Time` to `Item`; set `CreatedAt: is.CreatedAt` in `fromIssue`. Check `upsert` keeps it on update (it replaces from `fromIssue`). Add new `func (it Item) Issue() github.Issue` returning Number, Title, Author, Body, State (`github.State`), StateReason (`github.StateReason`), Labels and Assignees (copies), IsPR, CreatedAt, UpdatedAt, and ClosedAt (`*time.Time`, nil when `it.ClosedAt.IsZero()`). Fix the `Candidates` doc comment that says the mirror has no creation time. Reason: ticks need the creation time without a live read.
2. `internal/mirror/mirror.go`: add new `func (m *Mirror) All() []Item` (read-lock, clones of every item, issues only, open and closed, sorted by number; empty until loaded is not required, callers check `Loaded`). Reason: `enabledAt` needs the newest issue of any state, like the old `is:issue` search; `Candidates` returns open items only.
3. `internal/mirror/mirrortest/mirrortest.go` (defines `Live`): add `func (l Live) All() []mirror.Item` that builds from `ListIssues` with `State: github.StateAll`. Reason: keep `Live` satisfying `triage.Mirror`.
4. `internal/triage/loop.go`: add `All() []mirror.Item` to the `Mirror` interface. Add `Self string` to `Deps` ("known GitHub login; empty = resolved off-tick"). Add to `Loop`: `self string` and `identityPending bool` guarded by `l.mu`; in `New`, `self: d.Self`.
5. `internal/triage/loop.go` `Tick`: after the config/lead/credential checks, in this order:
   - `if !l.d.Mirror.Loaded() { l.offer(cfg, nil); return nil }` (nil Mirror counts as unloaded).
   - Read `self` under `l.mu`. If empty: if not `identityPending`, set it and `env.Inflight.Go("triage:identity", fn)`. fn uses `context.WithTimeout(wctx, 30*time.Second)`, calls `l.d.Reader.Identity`, on success stores `self`, on error logs `triage.identity_failed` at Warn, and always clears `identityPending` (under the lock). If `Inflight.Go` errors, clear the flag and log. Then `l.offer(cfg, nil); return nil`.
   - Remove the `Reader.Identity` call and use the cached `self` for `tick.self`.
   Wake the loop once identity is cached if `l.d.Wake` is set (`l.d.Wake("triage identity", l.Name())`) so the first real tick does not wait a full interval.
6. `internal/triage/intake.go` `enabledAt`: replace the `SearchIssues` call by a scan of `l.d.Mirror.All()` taking the max of `CreatedAt` and `UpdatedAt` (skip `IsPR`). No items: return zero. Keep the `metaEnabledAt` read/clear/store logic and the doc comment (reword "GitHub's timestamps" to "the mirror's"). Drop the now-unused `github.SearchOpts` use if the import is still needed elsewhere in the file (it is: `github.Issue`).
7. `internal/servecmd/triage.go` `triageLoop`: pass `Self`. Look at `wiring` (`internal/servecmd/serve.go` ~line 436, the `status-issue` startup step resolves `id.Login`) and store the login on `wiring` (new atomic string/field set there); `triageLoop` reads it if already set, else leaves `Self` empty. Also set it in `network_e2e_test.go` and `triage_e2e_test.go` `triage.Deps{...}` only if those tests then tick before identity resolves (see test step 8).
8. Existing tests: `internal/triage/harness_test.go` `newHarness`: set `Self: self` in `Deps` so existing ticks proceed; `mirror_test.go` `mirrorOf` already builds a loaded mirror (give it `All` via the real `*mirror.Mirror`). Update `internal/servecmd` e2e tests to set `Self` or tick twice. Update any intake test that relied on `SearchIssues` for `enabledAt` (`intake_test.go`) to seed the issues in the mirror.

### Network inputs
None.

### Test plan
Command: `make lint test` (or `go test ./internal/mirror/... ./internal/triage/... ./internal/controller/... ./internal/servecmd/...` while iterating).
- `internal/mirror/mirror_test.go` `TestItemIssueRoundTrip`: apply a `github.Issue` with CreatedAt, UpdatedAt, ClosedAt, labels, assignees; `Get(n).Issue()` equals the input (ClosedAt nil stays nil). Also `TestAll`: returns open and closed issues, not PRs, sorted, as copies.
- `internal/triage` `TestTickStaleOrUnloadedMirror` (new, e.g. in `mirror_test.go`): an unloaded `mirror.New(nil)`, `Self` set; `Tick` returns nil, no job row, no `GetIssue`/`ListIssues`/`SearchIssues`/`Identity` call on a counting Reader wrapper, and exactly one `Offer` with no candidates.
- `internal/controller/scheduler_test.go` extend `TestStalePausesClaims` (or add `TestStaleMirrorSkipsTick`): `deps.Stale` true means `Tick` is not called.
- `TestIdentityResolvedOnce` (`internal/triage`): `Self` empty, Reader counts `Identity` calls; first `Tick` makes no call itself and returns nil after offering nothing; after the inflight work finishes the count is 1; ten more ticks keep it at 1 and now proceed. Also a case with `Self` set: zero `Identity` calls. Failure case: `Identity` errors, flag clears and the next tick retries.
- `enabledAt` cases in `intake_test.go`: all mode takes max of created/updated from the mirror (closed items included); empty mirror gives zero and stores nothing; stored meta wins without a mirror read; leaving all mode clears meta. No `SearchIssues` calls.
- Edge: nil `Mirror`, and concurrent ticks while identity is pending start only one goroutine.

### Risk
Medium. Internal only, no migration, no protected paths, no new dependency. Changes `triage.Mirror` (consumer-side interface, adds `All`) and `triage.Deps` (adds `Self`). The first tick after start now does nothing until identity is cached (one tick delay, softened by the wake); there is a small concurrency surface (`self`, `identityPending` under `l.mu`, one goroutine).

### Size
M (about 250 changed lines including tests). Files: `internal/mirror/mirror.go`, `internal/mirror/mirror_test.go`, `internal/mirror/mirrortest/mirrortest.go`, `internal/triage/loop.go`, `internal/triage/intake.go`, `internal/triage/harness_test.go`, `internal/triage/intake_test.go`, `internal/triage/mirror_test.go`, `internal/servecmd/triage.go`, `internal/servecmd/serve.go`, `internal/servecmd/*_e2e_test.go`, `internal/controller/scheduler_test.go`.
