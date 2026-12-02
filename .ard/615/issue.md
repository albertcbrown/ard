---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/github

Issue #615, filed by the `missing-tests` scanner from `d8c738b6a1ece5524c00a2d6cfa66520f3caa23a`.

## Findings

<!-- ard:findings -->
- [ ] internal/github: sleepCtx is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/github:sleepCtx sev=low -->
- [ ] internal/github: str is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/github:str sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/github: sleepCtx is never run by tests</summary>

`sleepCtx` in `internal/github/transport.go:67` (package `github.com/albertcbrown/ard/internal/github`, unexported).

- Statements run by the module's tests: 0 of 7
- Named by a test: no

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/github/transport.go`

</details>

<details><summary>internal/github: str is never run by tests</summary>

`str` in `internal/github/convert.go:9` (package `github.com/albertcbrown/ard/internal/github`, unexported).

- Statements run by the module's tests: 0 of 3
- Named by a test: no

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/github/convert.go`

</details>

