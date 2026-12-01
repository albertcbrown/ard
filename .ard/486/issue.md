---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/executor

Issue #486, filed by the `missing-tests` scanner from `8ef8fdd5ef5962382179d6d32c8be7eaf71e2172`.

## Findings

<!-- ard:findings -->
- [ ] internal/executor: IsGitHubEnvName is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/executor:IsGitHubEnvName sev=medium -->
- [ ] internal/executor: CheckInputPath has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/executor:CheckInputPath sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/executor: IsGitHubEnvName is never run by tests</summary>

`IsGitHubEnvName` in `internal/executor/envpolicy.go:91` (package `github.com/albertcbrown/ard/internal/executor`, exported).

- Statements run by the module's tests: 0 of 1
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/executor/envpolicy.go`

</details>

<details><summary>internal/executor: CheckInputPath has no test that calls it</summary>

`CheckInputPath` in `internal/executor/validate.go:107` (package `github.com/albertcbrown/ard/internal/executor`, exported).

- Statements run by the module's tests: 8 of 8
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/executor/validate.go`

</details>

