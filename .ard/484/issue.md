---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/closeout

Issue #484, filed by the `missing-tests` scanner from `8ef8fdd5ef5962382179d6d32c8be7eaf71e2172`.

## Findings

<!-- ard:findings -->
- [ ] internal/closeout: ReviewPassed has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/closeout:ReviewPassed sev=low -->
- [ ] internal/closeout: Sanitize has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/closeout:Sanitize sev=low -->
- [ ] internal/closeout: adapter.Commit is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/closeout:adapter.Commit sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/closeout: ReviewPassed has no test that calls it</summary>

`ReviewPassed` in `internal/closeout/closeout.go:272` (package `github.com/albertcbrown/ard/internal/closeout`, exported).

- Statements run by the module's tests: 11 of 14
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/closeout/closeout.go`

</details>

<details><summary>internal/closeout: Sanitize has no test that calls it</summary>

`Sanitize` in `internal/closeout/comment.go:28` (package `github.com/albertcbrown/ard/internal/closeout`, exported).

- Statements run by the module's tests: 1 of 1
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/closeout/comment.go`

</details>

<details><summary>internal/closeout: adapter.Commit is never run by tests</summary>

`adapter.Commit` in `internal/closeout/commit.go:21` (package `github.com/albertcbrown/ard/internal/closeout`, unexported).

- Statements run by the module's tests: 0 of 7
- Named by a test: yes

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/closeout/commit.go`

</details>

