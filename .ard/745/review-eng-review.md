---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/snapshot/config.go"
    line: 107
    severity: high
    blocking: true
    message: |
      The config screen (`c`) does not show `intervals.issues`, which the issue's "Done when" list requires.
      The `Intervals` list built here stops at `approvals`, so the new interval never reaches `internal/ui/config.go`.
      Add `{"issues", time.Duration(iv.Issues)}` and a test or golden covering the config screen line.
  - file: "internal/servecmd/issues.go"
    line: 249
    severity: low
    message: |
      The doc comment starts with "issuesLoop owns..." but sits on the type `issuesTicker`.
      Rename it to match the type.
  - file: "internal/snapshot/issues.go"
    line: 549
    severity: low
    message: |
      The comment line was joined into one over-long line when the sentence was edited. Rewrap it.
---
The issues loop, cache replacement, `R` key and config key follow plan and issue, and the tests pass. The change is blocked because `intervals.issues` is not shown on the config screen, a stated acceptance item.

## Checks
- Lint: `make lint` ran `go vet ./...` and `gofmt -l .`; the only output was a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a fixture the change does not touch. Nothing was reported on changed files.
- Tests with coverage: `go test -cover` on servecmd (81.9%), snapshot (94.1%), ui (92.6%) and config (90.5%) all passed. The new loop, cache and reload code has direct tests, including the failure and timeout paths.
