# Plan for #683

## Implementation

### Steps
1. In `internal/scanner/stale/stale_test.go` add `TestTick` (new). Use the existing helpers `newEnv(t)`, `old()`, `cfg()`, `quiet`, `closedState`. Build `controller.Env{Log: quiet, Cfg: cfg()}` and call `c.Tick(context.Background(), env)` by name, so the scanner's coverage check sees `Closer.Tick` run. `controller` and `context` are already imported.
2. Subtests:
   - "closes eligible issue": seed `old()`, call `Tick`, expect nil error, issue closed with `github.ReasonNotPlanned`.
   - "no bot identity": build the fake with `fake.WithIdentity(github.Identity{Login: "alice", Kind: github.AuthToken})` and call `Tick`; expect `errors.Is(err, ErrNoBotIdentity)` and no writes (shows Tick returns run's error).
3. Run `go test ./internal/scanner/stale/ -run TestTick -cover`, then `make lint test`.

### Network inputs
None.

### Test plan
- `TestTick/closes eligible issue`: input one 40-day-old bot-authored pending scanner issue; expected: Tick returns nil, issue closed not-planned, comment and update writes. File: `internal/scanner/stale/stale_test.go`.
- `TestTick/no bot identity`: token-auth identity; expected: `ErrNoBotIdentity`, zero writes.
- Command: `make test`. Check `go test -coverpkg=./... ./internal/scanner/stale/` covers the Tick statement.

### Risk
Low. Test-only change; no protected paths, interfaces, migrations or concurrency touched.

### Size
S (about 35 changed lines). Files: `internal/scanner/stale/stale_test.go`.
