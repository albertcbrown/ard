# Plan for #1327

## Implementation

### Steps
1. New file `internal/servecmd/limitsnotify_test.go` (package `servecmd`, test-only; no production change). Reuse existing helpers in the package: `newTestWiring` (`reaping_test.go:37`), `gateWiring` and `fakeClock`/`limitT0` (`limits_test.go`), `policyOf` (existing, used by `limitsNotifyLoop`).
2. Add `TestLazyGateOpen`: build `w := gateWiring(t, &fakeClock{t: limitT0}, five, week)` (sets `w.lim`, so `limitsBook` returns it) and `g := lazyGate{w}`. Assert `g.Ready()` is nil.
3. In the same test, call `g.Summarize(policyOf(w.cfg.Load().Limits))`. With five=10, week=10 expect `(Summary{}, false)`. With five=95 (above StopAllPct 90) expect `ok == true`, `Window == "five_hour"`, `Percent == 95`, non-empty `Episode`. Make it table-driven.
4. Add `TestLazyGateMissedCount`: with `limitWiring`, call `w.lim.Missed(ctx)` twice, then expect `g.MissedCount() == 2`; with a fresh book expect 0.
5. Add `TestLazyGateBookUnavailable`: `w := newTestWiring(t)` (`w.lim` nil), then `w.Store.Close()` so `limits.Open` fails on `Meta` (the `t.Cleanup` Close in `newTestWiring` is a second close; check that it is tolerated, otherwise open a separate store and assign it to `w.Store`). Expect `Ready()` returns a non-nil error, `Summarize(limits.Policy{})` returns `(Summary{}, false)` and `MissedCount()` returns 0. Also assert that the failed open is not cached (`w.lim == nil`).
6. Run `go test ./internal/servecmd/ -run LazyGate -cover`, then `make lint test`.

### Network inputs
None.

### Test plan
All in `internal/servecmd/limitsnotify_test.go`, command `go test ./internal/servecmd/`:
- TestLazyGateOpen/not-limited: 10%/10% -> Ready nil, Summarize false.
- TestLazyGateOpen/limited: 95% five-hour -> Summarize true with window five_hour, percent 95.
- TestLazyGateMissedCount: 0 on a fresh book, 2 after two `Missed` calls.
- TestLazyGateBookUnavailable: closed store -> Ready error, Summarize false, MissedCount 0, book not cached.
Edge: a zero `limits.Policy` in the failure case; failure case: the store read fails.

### Risk
Low. Test-only, one package, no protected paths, no public interface change. The only fragility is the double Close of the store in the failure test.

### Size
S (about 90 changed lines in one new file: `internal/servecmd/limitsnotify_test.go`).
