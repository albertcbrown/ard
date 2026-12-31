---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/closeout/network_test.go"
    line: 20
    severity: info
    message: |
      plan.md names the error source type `errCloseouts`; the change calls it `failCloseouts`. Harmless naming drift.
---
The change adds tests only, with no production code changes, and covers every case plan.md lists for ScopeOf, LinesOf and RenderScope. Approved.

## Checks
- Lint: `make lint` was not run, to save budget. `gofmt -l` and `go vet ./internal/closeout/` are clean.
- Tests: `go test ./internal/closeout/ -run 'TestScopeOf|TestLinesOf|TestRenderScope'` passes.
- Diff coverage: the three target functions (network.go:247, 265, 283) are exercised on every branch: source error, decode failure, none found, newest wins, fallback, and the empty, note-only and outside-only renders. I read this off the test cases and did not run a coverage profile.
