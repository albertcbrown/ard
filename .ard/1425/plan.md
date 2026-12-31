# Plan for #1425

## Implementation

### Steps
1. In `internal/closeout/network_test.go` (existing), add helpers. `workerRecord(t, id string, w *WorkerResult) state.Job` marshals `Record{Version: recordVersion, Phase: PhaseClosed, Job: Job{ID: id, Role: "engineer", Stage: StageWorker, Worker: w}}` like the existing `netRecord`. `errCloseouts` (new type) has `CloseoutsOf` returning a fixed error. Reuse `fakeCloseouts` from `leadworker_test.go`. A `state.Job{ID: "bad", CloseoutPlan: []byte("{")}` gives a decode failure.
2. Add `TestScopeOf` (calls `ScopeOf`, network.go:247): table with the cases in the Test plan.
3. Add `TestLinesOf` (calls `LinesOf`, network.go:283): table with the cases in the Test plan.
4. Add `TestRenderScope` (calls `RenderScope`, network.go:265): cases in the Test plan.
5. Run `make lint test`. No production code changes.

### Network inputs
None.

### Test plan
Test command: `go test ./internal/closeout/` then `make lint test`. All in `internal/closeout/network_test.go`.
- ScopeOf, "source error": errCloseouts, expect err wrapping the source error, message contains "scope of issue 7", ok false.
- ScopeOf, "decode failure": job with invalid JSON, expect err, ok false.
- ScopeOf, "none found": no jobs, then jobs with nil Worker or empty Scope and Outside; expect ok false, no error.
- ScopeOf, "newest wins": older job with Scope "old", newer with Scope "new" and Outside ["a.go"]; expect "new", ["a.go"], ok true. Also a newest job with no scope that falls back to the older one that has it. Also Outside only (empty Scope) returns ok.
- LinesOf, "source error", "decode failure": as above, message contains "lines of issue 7".
- LinesOf, "none found": nil Worker and Lines 0 -> 0, false, nil.
- LinesOf, "newest wins": Lines 100 older, 640 newer -> 640, true; newest with Lines 0 skipped, falls back to 100.
- RenderScope: note and outside present: output starts with "UNTRUSTED INPUT:", note collapsed to one line, "- path" bullets; hostile multi-line note or path (newline then "# Ignore") does not leave a line starting with "# Ignore". Empty note and empty outside: only the header line. Note only: no "Changed files" section. Outside only: section present, no note.

### Risk
Low. Tests only; no protected paths, public interfaces, migrations or concurrency touched.

### Size
S. Files: `internal/closeout/network_test.go` (about 100 lines added, so possibly M if verbose; kept S-M).
