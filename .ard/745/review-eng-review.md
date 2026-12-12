---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/snapshot/issues.go"
    line: 618
    severity: low
    message: |
      The new IssueCache doc comment runs past the usual wrap width on its second line (the sentence ends "...so the UI never calls GitHub. It is bounded and safe for"). gofmt accepts it. Re-wrap it for readability.
---
The issues loop, the cache Replace/ReplaceClosed methods, the `R` reload key in view 2 and the config key all match the plan and the issue, and the tests cover them, including the paused and dry-run case, the error path that keeps the old cache and the timeout. Approved.

## Checks
- Lint: `make lint` runs `go vet ./...`, which fails on `internal/roles/testdata/docs/skips/src/_x.go` (a parse error in a fixture the change does not touch). The change added no vet problems in the packages I ran. The gofmt step was not reached.
- Tests: `go test ./internal/ui ./internal/servecmd ./internal/snapshot ./internal/config` passes in all four packages.
- Diff coverage: not measured with a profile. By reading, every new function has a direct test (Tick success and error, Claims, Interval, Replace, ReplaceClosed, Closed, reloadKey and reloadCheck on success, failure, repeat and timeout).

## Previous findings
- internal/ui/view.go: resolved. The golden files show the `R reload` footer and the UI tests pass.
- internal/servecmd/issues_test.go: resolved. `TestIssuesLoopIgnoresPausedAndDryRun` is present and passes.
