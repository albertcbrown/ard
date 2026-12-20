---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/reaper

Issue #1291, filed by the `missing-tests` scanner from `9fb9f17b808aafbb16adec8486836cd2113557f1`.

## Findings

<!-- ard:findings -->
- [ ] internal/reaper: Finisher.Tidy has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/reaper:Finisher.Tidy sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/reaper: Finisher.Tidy has no test that calls it</summary>

`Finisher.Tidy` in `internal/reaper/finish.go:392` (package `github.com/albertcbrown/ard/internal/reaper`, exported).

- Statements run by the module's tests: 7 of 11
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/reaper/finish.go`

</details>

