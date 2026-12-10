---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/scanner

Issue #682, filed by the `missing-tests` scanner from `a7e22fad1bfc6d9ccaa53cdec33077233971d80a`.

## Findings

<!-- ard:findings -->
- [ ] internal/scanner: Unavailable.Scan is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/scanner:Unavailable.Scan sev=medium -->
- [ ] internal/scanner: InlineCode has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/scanner:InlineCode sev=low -->
- [ ] internal/scanner: Snapshot.Sorted has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/scanner:Snapshot.Sorted sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/scanner: Unavailable.Scan is never run by tests</summary>

`Unavailable.Scan` in `internal/scanner/engines.go:43` (package `github.com/albertcbrown/ard/internal/scanner`, exported).

- Statements run by the module's tests: 0 of 1
- Named by a test: yes

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/scanner/engines.go`

</details>

<details><summary>internal/scanner: InlineCode has no test that calls it</summary>

`InlineCode` in `internal/scanner/marker.go:151` (package `github.com/albertcbrown/ard/internal/scanner`, exported).

- Statements run by the module's tests: 1 of 1
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/scanner/marker.go`

</details>

<details><summary>internal/scanner: Snapshot.Sorted has no test that calls it</summary>

`Snapshot.Sorted` in `internal/scanner/snapshot.go:77` (package `github.com/albertcbrown/ard/internal/scanner`, exported).

- Statements run by the module's tests: 10 of 11
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/scanner/snapshot.go`

</details>

