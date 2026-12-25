---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/agentjob

Issue #1347, filed by the `missing-tests` scanner from `4246c1d872459588b5a549856f664466aecbd947`.

## Findings

<!-- ard:findings -->
- [ ] internal/agentjob: NudgeMessage has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/agentjob:NudgeMessage sev=low -->
- [ ] internal/agentjob: ResumeCommand has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/agentjob:ResumeCommand sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/agentjob: NudgeMessage has no test that calls it</summary>

`NudgeMessage` in `internal/agentjob/nudge.go:59` (package `github.com/albertcbrown/ard/internal/agentjob`, exported).

- Statements run by the module's tests: 1 of 1
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/agentjob/nudge.go`

</details>

<details><summary>internal/agentjob: ResumeCommand has no test that calls it</summary>

`ResumeCommand` in `internal/agentjob/nudge.go:66` (package `github.com/albertcbrown/ard/internal/agentjob`, exported).

- Statements run by the module's tests: 3 of 3
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/agentjob/nudge.go`

</details>

