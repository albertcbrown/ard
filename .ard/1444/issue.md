---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/closeout

Issue #1444, filed by the `missing-tests` scanner from `7679e39e995dae0613451170925768976d604a03`.

## Findings

<!-- ard:findings -->
- [ ] internal/closeout: PlanSectionLines has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/closeout:PlanSectionLines sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/closeout: PlanSectionLines has no test that calls it</summary>

`PlanSectionLines` in `internal/closeout/allow.go:208` (package `github.com/albertcbrown/ard/internal/closeout`, exported).

- Statements run by the module's tests: 8 of 8
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/closeout/allow.go`

</details>

