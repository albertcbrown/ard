---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/agent

Issue #1152, filed by the `missing-tests` scanner from `4fd5e82b1d0649d001a9c99e41fc76c28d88e398`.

## Findings

<!-- ard:findings -->
- [ ] internal/agent: HeadLines has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/agent:HeadLines sev=low -->
- [ ] internal/agent: PlainOrMalformed has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/agent:PlainOrMalformed sev=low -->
- [ ] internal/agent: ResultPreview has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/agent:ResultPreview sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/agent: HeadLines has no test that calls it</summary>

`HeadLines` in `internal/agent/display.go:104` (package `github.com/albertcbrown/ard/internal/agent`, exported).

- Statements run by the module's tests: 6 of 7
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/agent/display.go`

</details>

<details><summary>internal/agent: PlainOrMalformed has no test that calls it</summary>

`PlainOrMalformed` in `internal/agent/display.go:95` (package `github.com/albertcbrown/ard/internal/agent`, exported).

- Statements run by the module's tests: 4 of 4
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/agent/display.go`

</details>

<details><summary>internal/agent: ResultPreview has no test that calls it</summary>

`ResultPreview` in `internal/agent/display.go:117` (package `github.com/albertcbrown/ard/internal/agent`, exported).

- Statements run by the module's tests: 3 of 3
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/agent/display.go`

</details>

