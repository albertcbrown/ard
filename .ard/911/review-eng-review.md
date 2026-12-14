---
role: eng-review
status: done
attempt: 2
verdict: approve
---
The previous blocking finding is fixed. `insertMarks` now moves a mark whose entry a filter hid to the nearest earlier visible entry, and `TestMarkWithFilter` covers it, including raw mode. The change follows plan.md and the tests pass.

## Checks
- Lint: `make lint` not run. `gofmt -l internal/ui` is clean.
- Tests: `go test ./internal/ui ./internal/keymap ./internal/docscheck` pass, goldens included.
- Diff coverage: not measured. From reading the tests, the production prune calls on both the Log tab and the job page, the filter path, the toast paths and the cache key are all exercised.

## Previous findings
- internal/ui/logmarks_test.go (missing TestMarkWithFilter, marks vanish under a filter): resolved
- internal/ui/logmarks_test.go (prune tests bypassed production code): resolved. `TestMarkPrunedOnTrim` and `TestMarkJobPagePrunedOnTrim` now drive the trim through `load` and `tick`.
- internal/ui/logmarks_test.go (dead code in TestMarkGoldens): resolved. A minor leftover remains in `TestMarkJobPage`, where `al` is barely used. It does no harm.
- internal/ui/keys_remap_test.go (`m` now taken on the Log tab): no longer applicable. It was an info note.
