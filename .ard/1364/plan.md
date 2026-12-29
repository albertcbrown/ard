# Plan for #1364

## Implementation

### Steps
1. `internal/deps/deps_test.go`, in `TestRunnerRelease` (line 525): replace `e.f.AddLabels(ctx, 1, "ard:hold")` with
   `if err := e.f.AddLabels(ctx, 1, "ard:hold"); err != nil { t.Fatal(err) }`. Reason: errcheck flags the dropped error, and a failed label would make the test pass or fail for the wrong reason.

### Network inputs
None.

### Test plan
- Existing `TestRunnerRelease` in `internal/deps/deps_test.go`: expected to pass unchanged.
- Run `go test ./internal/deps/` then `make lint test`; errcheck must no longer report the line.
- Failure case: not separately testable; the check only guards the fixture setup.

### Risk
Low. Test-only change, no protected paths or public interfaces. Issue #1318 also touches internal/deps; a rebase may be needed for whichever merges second.

### Size
S. Files: internal/deps/deps_test.go (about 3 lines).
