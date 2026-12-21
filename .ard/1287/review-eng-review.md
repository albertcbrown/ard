---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds one new test file that covers every case plan.md lists for `SyntheticOpen`, its store-error path and `FirstLine`. It passes, and there is no production code change. Approved.

## Checks
- `go test ./internal/scanner/ -run 'TestSyntheticOpen|TestFirstLine' -cover`: ok. The coverage figure is for the whole package, so it says little here.
- `make lint`: it stopped on a parse error in `internal/roles/testdata/docs/skips/src/_x.go`. The change doesn't touch that file, so the error was already there. It reported nothing on the changed file.
- Diff coverage: `SyntheticOpen` (4 statements) and `FirstLine` are both called by name. The `Findings` and `Suppressions` error branches are both tested.
