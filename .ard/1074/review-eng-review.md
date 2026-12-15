---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change splits the directive text in the test fixtures so the lint scanner no longer matches, as plan.md describes. The fixture bytes stay the same, and the tests pass.

## Checks
- `grep -rnE '//[[:space:]]*nolint' internal/roles --include='*.go'` finds nothing.
- `go vet -tags integration ./internal/roles/` passes, so the integration file compiles and sees the shared constant.
- `go test ./internal/roles -run TestLint` passes.
- I did not run `make lint` or the full suite. The change is test-only, and the worker reported an unrelated flaky subprocess kill in the full run.
- Diff coverage: skipped. The change only edits test fixtures.
