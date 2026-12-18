---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds table-driven `TestLocate` and `TestValidRow` to the costblock tests. They match plan.md's test plan case for case, and no production code changed. Approved.

## Checks
- Lint: the repository lint entry point was not run. I ran `go vet ./internal/costblock/` and `gofmt -l internal/costblock`, and both reported nothing.
- Tests: `go test -run 'TestLocate|TestValidRow' -v ./internal/costblock/` passes. The "end before begin" case exercises the previously uncovered `s < 0` branch of `Locate`.
- Diff coverage: every added line is test code that runs. `Locate` and `ValidRow` are now called by name.
