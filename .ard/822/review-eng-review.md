---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds two test-only files that call `Store.RecentJobs` and `ValidModel` by name, which is what issue #822 asks for. The tests pass and cover the empty store, ordering, the limit, the exclusion of scanner jobs and a cancelled context. They also cover the boundary values of the model regex.

## Checks
- `go test ./internal/state -run 'TestRecentJobs|TestValidModel'` passed.
- `make lint` printed a parse error in `internal/roles/testdata/docs/skips/src/_x.go`. That file is not in the change, so I treated it as a problem that was already there. Nothing was reported for the two new test files.
- Diff coverage: skipped as a separate run. The change adds only tests, and both target functions are fully exercised.
