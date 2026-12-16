---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/initcmd

Issue #1166, filed by the `missing-tests` scanner from `4fd5e82b1d0649d001a9c99e41fc76c28d88e398`.

## Findings

<!-- ard:findings -->
- [ ] internal/initcmd: Init has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/initcmd:Init sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/initcmd: Init has no test that calls it</summary>

`Init` in `internal/initcmd/initcmd.go:41` (package `github.com/albertcbrown/ard/internal/initcmd`, exported).

- Statements run by the module's tests: 2 of 16
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/initcmd/initcmd.go`

</details>

