---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds tests for DiscoverInstallation, DefaultAPIBaseURL and IsTransientToken, the three functions the issue lists. It touches only a test file, and the tests pass. Approved.

## Checks
- Lint: `make lint` fails on `internal/roles/testdata/docs/skips/src/_x.go`, a deliberately malformed testdata file this change does not touch. It reports nothing on the changed file.
- Targeted tests: `go test ./internal/github -run 'TestAppAuthDiscover|TestDefaultAPI|TestIsTransient'` passes.
- Diff coverage: the diff adds only test code. Every function the issue names is now called by name, and the branches of IsTransientToken are each covered by a table case.
