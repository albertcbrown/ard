---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/closeout

Issue #1325, filed by the `missing-tests` scanner from `419379e332dbc338f655b85f7c5e0709d6a3b215`.

## Findings

<!-- ard:findings -->
- [ ] internal/closeout: TriageOf has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/closeout:TriageOf sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/closeout: TriageOf has no test that calls it</summary>

`TriageOf` in `internal/closeout/network.go:191` (package `github.com/albertcbrown/ard/internal/closeout`, exported).

- Statements run by the module's tests: 10 of 11
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/closeout/network.go`

</details>

