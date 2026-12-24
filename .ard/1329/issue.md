---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/triagelevel

Issue #1329, filed by the `missing-tests` scanner from `419379e332dbc338f655b85f7c5e0709d6a3b215`.

## Findings

<!-- ard:findings -->
- [ ] internal/triagelevel: ValidArea has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/triagelevel:ValidArea sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/triagelevel: ValidArea has no test that calls it</summary>

`ValidArea` in `internal/triagelevel/triagelevel.go:33` (package `github.com/albertcbrown/ard/internal/triagelevel`, exported).

- Statements run by the module's tests: 1 of 1
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/triagelevel/triagelevel.go`

</details>

