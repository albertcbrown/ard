# Plan for #1370

## Implementation

### Steps
1. `internal/servecmd/statussummary.go` `newSummaryLoop` (line ~61): replace `snap: w.snap.Take` with a late-bound closure `func(ctx context.Context) snapshot.Snapshot` that reads `w.snap` at tick time. Reordering is not possible: `w.snap` needs `cc` (the controller), which is built from the loops `registerLoops` returns. Make the closure return a second value or keep the signature and add a nil check: change the field to `snap func(ctx context.Context) (snapshot.Snapshot, bool)` returning `false` when `w.snap == nil`. Update `summaryLoop.facts` accordingly (or check in `Tick` before `facts`).
2. `statussummary.go` `Tick`: after the `n <= 0` check, if the taker is unavailable log `status.summary_skipped` with `reason=no_snapshot` once (new `warned bool` field under `l.mu`, or `sync.Once`) and return nil without writing. Do the check before taking `l.mu` work/`GetIssue`.
3. Update the existing `summaryLoop{...}` literal in `statussummary_test.go` (`newSummaryEnv`, line ~45) to the new `snap` signature.
4. Audit the other loops built in `registerLoops` (`serve.go:850`): the fields `serve` sets after `registerLoops` is called at `serve.go:376` are `w.host` and `w.snap` (`serve.go:461-462`) and `w.ctl` (`serve.go:463`, already read through `Load()` in `wake.go`). Only `newSummaryLoop` binds `w.snap`. `w.host` is only read by the snapshot taker (`snapshot.go:100`). Record this audit result in a short comment on `registerLoops`; fix any other early binding found by grepping `w\.snap|w\.host` in the loop constructors.
5. Add tests (see plan).

### Network inputs
None.

### Test plan
Command: `go test ./internal/servecmd/...`, then `make lint test`.
- `TestSummaryLoopNilSnapshotSkips` (`statussummary_test.go`): loop whose taker is nil; tick twice; expect no panic, no `UpdateIssueBody` call, exactly one `status.summary_skipped reason=no_snapshot` log line.
- `TestSummaryLoopWiringOrder` (`statussummary_test.go` or `wiring_test.go`): build a `wiring` with fakes (GitHub fake with a status issue body, `statusIssue` set), call the real `registerLoops(w)`, pick the loop named `summaryName`, THEN set `w.snap` to a real `snapshot.Taker` (the order `serve` uses), run one `Tick`; expect no panic and the body on the GitHub fake contains the `ard:summary` section. Look at `rebuild_test.go:195` for an existing way to build a wiring and call `registerLoops`.
- Edge: the tick before `w.snap` is set skips, the tick after it is set writes (same loop instance).
- Existing summary tests keep passing.

### Risk
Low. Change is confined to `internal/servecmd`, no public interface, config, migration or protected path. The loop runs under the tick mutex; the new once-flag must be guarded by it.

### Size
S–M (about 100 changed lines, mostly tests). Files: `internal/servecmd/statussummary.go`, `internal/servecmd/statussummary_test.go`, possibly `internal/servecmd/serve.go` (comment only).
