# Plan for #1058

## Implementation

### Steps
All eight findings are in `internal/scanner`. Every ignored error is a read-only handle close or a best-effort temp-file cleanup, so none can change a result. Discard each one explicitly with `_ =`; no new symbols.

1. `internal/scanner/engine_agent.go`: replace `defer rc.Close()` (~line 167), `defer root.Close()` (~250 in `readFindings`, ~295 in `existsIn`) and `defer f.Close()` (~264) with `defer func() { _ = X.Close() }()`. Reason: read-only handles; a close error after a successful read is not actionable, and `readFindings` deliberately returns fixed, content-free errors.
2. `internal/scanner/engine_exec.go` (~135): `defer func() { _ = rc.Close() }()`. Same reason (log stream reader).
3. `internal/scanner/logredact.go` (~78): `_ = os.Remove(tmp)`, with a one-line comment: after a successful rename the temp file is already gone, so the error is expected; on failure it is best-effort cleanup and `reason` is already set.
4. Tests: `harness_test.go` (~147) `t.Cleanup(func() { _ = db.Close() })`; `loop_test.go` (~68) `t.Cleanup(func() { _ = f.reg.Close() })`; `pipeline_test.go` (~644 and ~738) `defer func() { _ = dry.Close() }()`.
5. Re-grep `internal/scanner` for any other unchecked `Close`/`Remove` the linter reports (the issue lists line numbers that may have shifted) and fix in the same way.

### Network inputs
None.

### Test plan
- No new tests: the change is behaviour-neutral.
- Run `make lint` (expect no errcheck findings under `internal/scanner`) and `go test ./internal/scanner/...`, then `make test`.
- Existing tests that cover the touched paths: findings-file read cases (missing, non-regular, oversize) and the log-redaction tests in `internal/scanner`.
- Failure case: if lint still reports a site, fix it the same way.

### Risk
Low. No behaviour change, no public interface, migration or concurrency change. `internal/scanner` is not shown as protected here; the worker should check `merge.protected_paths` in `.ard/config.yaml`. The code is security-sensitive (log redaction, findings read), but only ignored errors become explicit.

### Size
S (about 10 changed lines). Files: `internal/scanner/engine_agent.go`, `engine_exec.go`, `logredact.go`, `harness_test.go`, `loop_test.go`, `pipeline_test.go`.
