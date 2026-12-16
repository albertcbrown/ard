---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/jobexec

Issue #1167, filed by the `missing-tests` scanner from `4fd5e82b1d0649d001a9c99e41fc76c28d88e398`.

## Findings

<!-- ard:findings -->
- [ ] internal/jobexec: peekChild is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/jobexec:peekChild sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/jobexec: peekChild is never run by tests</summary>

`peekChild` in `internal/jobexec/reap_linux.go:16` (package `github.com/albertcbrown/ard/internal/jobexec`, unexported).

- Statements run by the module's tests: 0 of 8
- Named by a test: no

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/jobexec/reap_linux.go`

</details>

