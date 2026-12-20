---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/executor/workspace

Issue #1289, filed by the `missing-tests` scanner from `9fb9f17b808aafbb16adec8486836cd2113557f1`.

## Findings

<!-- ard:findings -->
- [ ] internal/executor/workspace: Workspace.WorkEntries has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/executor/workspace:Workspace.WorkEntries sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/executor/workspace: Workspace.WorkEntries has no test that calls it</summary>

`Workspace.WorkEntries` in `internal/executor/workspace/entries.go:68` (package `github.com/albertcbrown/ard/internal/executor/workspace`, exported).

- Statements run by the module's tests: 19 of 25
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/executor/workspace/entries.go`

</details>

