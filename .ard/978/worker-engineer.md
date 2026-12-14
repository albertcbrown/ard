---
role: engineer
status: done
attempt: 1
---
Clears the twelve errcheck findings in internal/jobexec without changing runtime behaviour: best-effort calls in exec.go are discarded explicitly, and test setup errors now fail loudly.

## Changes
- internal/jobexec/exec.go: deferred closes, the stderr write, the error-path `f.Close` calls, `filepath.WalkDir` and `os.Chmod` in `groupReadable` are explicitly discarded with `_ =`. Comments say why. The final `return f.Close()` is unchanged.
- internal/jobexec/exec_test.go: new `check` helper makes the fake agent exit 3 when its setup fails. `setup` and the planted-done-marker test use `t.Fatal`. Output writes and the cleanup `syscall.Kill` are discarded explicitly.

## Testing
- `go test ./internal/jobexec/` passes.
- `golangci-lint run ./internal/jobexec/...` reports 0 issues.
- No new tests, since behaviour is unchanged.

## Open issues
None.
