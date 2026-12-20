---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/prgate

Issue #1290, filed by the `missing-tests` scanner from `9fb9f17b808aafbb16adec8486836cd2113557f1`.

## Findings

<!-- ard:findings -->
- [ ] internal/prgate: ResolveApps has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/prgate:ResolveApps sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/prgate: ResolveApps has no test that calls it</summary>

`ResolveApps` in `internal/prgate/checks.go:177` (package `github.com/albertcbrown/ard/internal/prgate`, exported).

- Statements run by the module's tests: 5 of 16
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/prgate/checks.go`

</details>

