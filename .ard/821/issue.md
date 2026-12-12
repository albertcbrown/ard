---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/state

Issue #821, filed by the `missing-tests` scanner from `6791e777ce8dcaa60a2909a861559a6dd2951663`.

## Findings

<!-- ard:findings -->
- [ ] internal/state: Store.ScannerJobs is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/state:Store.ScannerJobs sev=medium -->
- [ ] internal/state: Tokens.Counted is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/state:Tokens.Counted sev=medium -->
- [ ] internal/state: Store.CloseoutsOf has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/state:Store.CloseoutsOf sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/state: Store.ScannerJobs is never run by tests</summary>

`Store.ScannerJobs` in `internal/state/jobs.go:817` (package `github.com/albertcbrown/ard/internal/state`, exported).

- Statements run by the module's tests: 0 of 4
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/state/jobs.go`

</details>

<details><summary>internal/state: Tokens.Counted is never run by tests</summary>

`Tokens.Counted` in `internal/state/usage.go:254` (package `github.com/albertcbrown/ard/internal/state`, exported).

- Statements run by the module's tests: 0 of 1
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/state/usage.go`

</details>

<details><summary>internal/state: Store.CloseoutsOf has no test that calls it</summary>

`Store.CloseoutsOf` in `internal/state/jobs.go:441` (package `github.com/albertcbrown/ard/internal/state`, exported).

- Statements run by the module's tests: 10 of 13
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/state/jobs.go`

</details>

