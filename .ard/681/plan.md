# Plan for #681

## Implementation

### Steps
1. Edit `internal/reviewfix/loop_test.go` (existing, package `reviewfix`): add `TestTickTimeout`. Build a loop with `newHarness(t, 1, false).loop` and call `loop.TickTimeout(nil)` and `loop.TickTimeout(h.cfg)`; both must equal `5*time.Minute`. Also assert `var _ controller.TickTimeouter = (*Loop)(nil)` (new, in the test file) so the interface contract is checked. Reason: the scanner needs a test that names `Loop.TickTimeout` and executes `loop.go:95`.
2. Same file: add `TestRequestRound` with two subtests using `newHarness`, `h.seed(...)`, and `h.loop.RequestRound(ctx, Request{...})` called directly:
   - "starts a round": seed an issue with `lblWorkerDone` on the issue and a PR; call with `Max: 2`, `Reason: ReasonReview`, `Roles: []string{engRev}`. Expect `(true, nil)`, `h.phases(issue) == "requested"`, and `h.has(issue, lblWorkerDone)` false.
   - "at the cap": call a first time with `Max: 1`, then again. The second must return `(false, nil)`, `h.phases` is `"requested,capped"`, `h.has(issue, labels.NeedsHuman)` true, and `h.comments(issue) == 1`.
   - Optional failure case: no worker done label on the issue, so RemoveLabel may error; only add it if the fake returns an error there (check `internal/github/fake`), expecting `(true, err)` with the round still recorded.
3. Run `go test ./internal/reviewfix/ -run 'TestTickTimeout|TestRequestRound' -cover`, then `make lint test`. No production code changes.

### Network inputs
None.

### Test plan
- TestTickTimeout: input nil and non-nil config; expected 5m; `internal/reviewfix/loop_test.go`.
- TestRequestRound/starts a round: expected `true`, phase `requested`, worker done label removed.
- TestRequestRound/at the cap: expected `false`, phases `requested,capped`, needs-human label, one comment.
- Command: `make lint test`. Coverage check: `go test -coverpkg=./... ./internal/reviewfix/`.

### Risk
Low. Tests only, in one package, no protected paths, no interfaces or migrations touched.

### Size
S. Files touched: `internal/reviewfix/loop_test.go`.
