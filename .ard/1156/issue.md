---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/committer

Issue #1156, filed by the `missing-tests` scanner from `4fd5e82b1d0649d001a9c99e41fc76c28d88e398`.

## Findings

<!-- ard:findings -->
- [ ] internal/committer: SecretShaped has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/committer:SecretShaped sev=low -->
- [ ] internal/committer: guardReason.Error is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/committer:guardReason.Error sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/committer: SecretShaped has no test that calls it</summary>

`SecretShaped` in `internal/committer/codepath.go:93` (package `github.com/albertcbrown/ard/internal/committer`, exported).

- Statements run by the module's tests: 18 of 18
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/committer/codepath.go`

</details>

<details><summary>internal/committer: guardReason.Error is never run by tests</summary>

`guardReason.Error` in `internal/committer/request.go:123` (package `github.com/albertcbrown/ard/internal/committer`, unexported).

- Statements run by the module's tests: 0 of 1
- Named by a test: yes

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/committer/request.go`

</details>

