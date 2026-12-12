---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/state

Issue #822, filed by the `missing-tests` scanner from `6791e777ce8dcaa60a2909a861559a6dd2951663`.

## Findings

<!-- ard:findings -->
- [ ] internal/state: Store.RecentJobs has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/state:Store.RecentJobs sev=low -->
- [ ] internal/state: ValidModel has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/state:ValidModel sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/state: Store.RecentJobs has no test that calls it</summary>

`Store.RecentJobs` in `internal/state/jobs.go:806` (package `github.com/albertcbrown/ard/internal/state`, exported).

- Statements run by the module's tests: 3 of 4
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/state/jobs.go`

</details>

<details><summary>internal/state: ValidModel has no test that calls it</summary>

`ValidModel` in `internal/state/usage.go:40` (package `github.com/albertcbrown/ard/internal/state`, exported).

- Statements run by the module's tests: 1 of 1
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/state/usage.go`

</details>

