---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds tests only, covering TokenCount.String, TokenCount.MarshalYAML and LabelRunes, which are the three findings in the issue. The tests pass and match the code. Approved.

## Checks
- Tests: `go test ./internal/config` passes.
- Lint: `make lint` fails with a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a file this change does not touch. It reports nothing on the changed files. `go vet ./internal/config` is clean.
- Diff coverage: each new test calls its target function by name, so all three are executed. I did not generate a coverage profile.
