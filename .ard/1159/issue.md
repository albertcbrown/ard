---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/deps

Issue #1159, filed by the `missing-tests` scanner from `4fd5e82b1d0649d001a9c99e41fc76c28d88e398`.

## Findings

<!-- ard:findings -->
- [ ] internal/deps: Ignored has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/deps:Ignored sev=low -->
- [ ] internal/deps: WouldCycle has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/deps:WouldCycle sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/deps: Ignored has no test that calls it</summary>

`Ignored` in `internal/deps/deps.go:62` (package `github.com/albertcbrown/ard/internal/deps`, exported).

- Statements run by the module's tests: 5 of 5
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/deps/deps.go`

</details>

<details><summary>internal/deps: WouldCycle has no test that calls it</summary>

`WouldCycle` in `internal/deps/apply.go:44` (package `github.com/albertcbrown/ard/internal/deps`, exported).

- Statements run by the module's tests: 17 of 19
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/deps/apply.go`

</details>

