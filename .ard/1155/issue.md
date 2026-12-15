---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/cli

Issue #1155, filed by the `missing-tests` scanner from `4fd5e82b1d0649d001a9c99e41fc76c28d88e398`.

## Findings

<!-- ard:findings -->
- [ ] internal/cli: NewRoot has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/cli:NewRoot sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/cli: NewRoot has no test that calls it</summary>

`NewRoot` in `internal/cli/root.go:14` (package `github.com/albertcbrown/ard/internal/cli`, exported).

- Statements run by the module's tests: 10 of 10
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/cli/root.go`

</details>

