---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/agentjob

Issue #987, filed by the `missing-tests` scanner from `a111494962f20577f981efdb51812ea333509e55`.

## Findings

<!-- ard:findings -->
- [ ] internal/agentjob: InputDir has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/agentjob:InputDir sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/agentjob: InputDir has no test that calls it</summary>

`InputDir` in `internal/agentjob/job.go:20` (package `github.com/albertcbrown/ard/internal/agentjob`, exported).

- Statements run by the module's tests: 1 of 1
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/agentjob/job.go`

</details>

