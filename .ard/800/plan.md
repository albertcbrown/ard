# Plan for #800

## Implementation

### Steps
1. Edit `internal/servecmd/jobinfo_test.go` (existing file, so the helpers `openStore`, `newJob`, `commitFiles`, `logName` are reused; no production change). Add `TestJobInfoCommittedLog`, table-driven, calling `newJobInfoSource(s, gitx.New(""), bare).CommittedLog(ctx, id)` where `bare` comes from `commitFiles`:
   - "log committed": job via `newJob(t, s, 5)`, files `{".ard/5/logs/" + logName(j, time.Second): "redacted log"}`. Expect `("redacted log", true, nil)`. This runs the `f.Label == "log" && f.Present` branch and the `s.File` return.
   - "no log committed": files `{".ard/5/worker-engineer.md": "x"}`. Expect `("", false, nil)`, which covers the fall-through return.
   - "unknown job": id `"nope"`. Expect a non-nil error, empty content, `ok == false`. This covers the `s.Job` error return.
   Also assert the interface is satisfied with `var _ committedLogs = (*jobInfoSource)(nil)`.
2. Run `go test ./internal/servecmd/ -run 'TestJobInfo' -cover`, then `make lint test`.

### Network inputs
None.

### Test plan
- File: `internal/servecmd/jobinfo_test.go`, test `TestJobInfoCommittedLog`; the three cases above (log committed, no log committed, unknown job).
- Edge: a log committed only outside the 'logWindow' counts as none (optional fourth case, using `logName(j, -time.Hour)`; expect `ok == false`).
- Command: `make test` (`go test ./...`); `CommittedLog` should show 7 of 7 statements covered.

### Risk
Low. Test-only change in one package. It touches no protected path, public interface, migration or security-sensitive code, and adds no concurrency.

### Size
S. One file touched: `internal/servecmd/jobinfo_test.go` (about 40 added lines).
