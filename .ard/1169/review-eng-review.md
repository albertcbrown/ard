---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds tests that call RenderPause, RenderResume and RenderNoSignal by name, which is what the issue asks for. They pass and check the real output, including the hostile-window and no-"@" cases. Approved.

## Checks
- Tests: `go test ./internal/limits/notify -run TestRender -v` passes, including all subtests.
- Lint: `make lint` ended with a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a fixture the change does not touch. It reported nothing on the changed file.
- Diff coverage: the change adds only test code. The three render functions are now called by tests, and the tests cover both branches of RenderPause's reset-time check.
