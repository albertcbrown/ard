---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/triagelevel

Issue #1328, filed by the `missing-tests` scanner from `419379e332dbc338f655b85f7c5e0709d6a3b215`.

## Findings

<!-- ard:findings -->
- [ ] internal/triagelevel: IsEscalation has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/triagelevel:IsEscalation sev=low -->
- [ ] internal/triagelevel: RiskRank has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/triagelevel:RiskRank sev=low -->
- [ ] internal/triagelevel: SizeRank has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/triagelevel:SizeRank sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/triagelevel: IsEscalation has no test that calls it</summary>

`IsEscalation` in `internal/triagelevel/triagelevel.go:45` (package `github.com/albertcbrown/ard/internal/triagelevel`, exported).

- Statements run by the module's tests: 3 of 3
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/triagelevel/triagelevel.go`

</details>

<details><summary>internal/triagelevel: RiskRank has no test that calls it</summary>

`RiskRank` in `internal/triagelevel/triagelevel.go:30` (package `github.com/albertcbrown/ard/internal/triagelevel`, exported).

- Statements run by the module's tests: 1 of 1
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/triagelevel/triagelevel.go`

</details>

<details><summary>internal/triagelevel: SizeRank has no test that calls it</summary>

`SizeRank` in `internal/triagelevel/triagelevel.go:27` (package `github.com/albertcbrown/ard/internal/triagelevel`, exported).

- Statements run by the module's tests: 1 of 1
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/triagelevel/triagelevel.go`

</details>

