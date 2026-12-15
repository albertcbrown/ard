---
role: engineer
status: done
attempt: 1
---
Fixes the two errcheck findings in internal/snapshot test files: the store close in a test cleanup now fails the test on error, and a deliberately ignored Sscanf error is discarded explicitly.

## Changes
- internal/snapshot/eta_test.go: the cleanup checks the `st.Close()` error and reports it with `t.Errorf`.
- internal/snapshot/mirror_helper_test.go: `_, _ = fmt.Sscanf(...)` with a comment saying a non-numeric name leaves Number at 0.

## Testing
The previous run failed in `TestTriageEndToEndGate` (internal/servecmd): "Unable to read current working directory" from git in a temp clone. This is unrelated to the change, which touches only snapshot test files. Rerunning that test alone passes, so it was a flake. `go test ./internal/snapshot` passes.

## Open issues
- The servecmd test is flaky under the full suite (cwd removed by a parallel test's temp-dir cleanup); not addressed here.
