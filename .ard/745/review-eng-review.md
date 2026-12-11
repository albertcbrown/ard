---
role: eng-review
status: done
attempt: 3
verdict: approve
---
The issues loop, the `intervals.issues` key and the `R` reload on view 2 match plan.md and the issue's "Done when" list. Both findings from the previous round are fixed, and the tests cover the loop, the cache, the config key and the UI flow. Approved.

## Checks
- Lint: the repository's `make lint` was not run. `gofmt -l internal/` flags only `internal/roles/testdata/docs/skips/src/_x.go`, a testdata file this change does not touch.
- Tests: `go test ./internal/ui ./internal/servecmd ./internal/snapshot ./internal/config` passes.
- Diff coverage: not measured with a profile. Reading the diff, the new loop, `Replace`, `ReplaceClosed`, `reloadKey` and `reloadCheck` each have a test, including the failure, timeout and repeat-press paths.
- `HTTP.ListIssues` pages through all results (100 per page), so the open set is complete.

## Previous findings
- internal/snapshot/config.go: resolved; `issues` is now in the config screen interval list, and a test checks it.
- internal/servecmd/issues.go (doc comment): resolved; the comment now names `issuesTicker`.
