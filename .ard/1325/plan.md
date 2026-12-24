# Plan for #1325

## Implementation

### Steps
1. Add new file `internal/closeout/triageof_test.go` (package `closeout`; its own file so it does not conflict with #1318, which edits `closer_test.go` and `wake_test.go`). Add `TestTriageOf`, table-driven, reusing the existing helpers `triageRec` and `stageStore` from `network_test.go`. Call `TriageOf(ctx, store, 7)` and check `Assessment`, job ID, `ok` and `err`.
2. For the store-error case, add a small new type in the same file, `errStore`, with `CloseoutsOf(context.Context, int, string) ([]state.Job, error)` returning a sentinel; assert `errors.Is(err, sentinel)` and `ok == false`.
3. For the decode-failure case, use a `state.Job{ID: "x", CloseoutPlan: []byte("{")}` and assert an error.
4. No production code changes.

### Network inputs
None.

### Test plan
File: `internal/closeout/triageof_test.go`. Command: `make lint test` (or `go test ./internal/closeout/ -run TestTriageOf`).
- no records: empty store, expect zero Assessment, "", ok=false, err=nil.
- newest done engineer wins: engineer done "01" (Size S) and "03" (Size L, Risk high, Areas [security]), expect the "03" values and jobID "03", ok=true.
- order independence: put "03" before "01" in the slice, same result (by ID, not position).
- ignored records: a newer engineer record with `OutcomeNeedsHuman` or `OutcomeFailed`, and a newer `lead` done record, are skipped; the older done engineer is returned.
- only non-matching records: expect ok=false.
- empty assessment fields: done engineer with empty Plan, expect ok=true with zero Assessment.
- store error: wrapped sentinel, ok=false.
- malformed record (bad JSON, or wrong version): error returned, ok=false.

### Risk
Low. Test-only change, no protected paths, no public interface changes.

### Size
S (about 90 changed lines in a single new file): `internal/closeout/triageof_test.go`.
