---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/dashboard_jobs.go"
    line: 96
    severity: low
    message: |
      Some narrow-width branches are not executed by the tests: the fold/overflow tail, the level-4 role-width shrink (about lines 164 and 224), and a few jobsTable branches.
      Consider adding a case with a very small inner width and a case with a capped role.
---
The Jobs box now shows session, 24h, 7d and 30d cost per role plus session job counts. It reads the counts with one `CountEndedSince` call per snapshot, as the plan says. The tests cover the specified cases and I found no blocking defects.

## Checks
- `make lint`: `go vet ./...` reports only `internal/roles/testdata/docs/skips/src/_x.go:3:8: expected ')'`, a fixture file the change did not touch. Nothing on the changed files.
- `go test ./internal/ui ./internal/snapshot -cover`: both pass (92.6% and 92.9%).
- Diff coverage: `dashboard_jobs.go` is 91-100% per function. The unexecuted blocks are listed in the low finding.
