---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/reviewer

Issue #680, filed by the `missing-tests` scanner from `a7e22fad1bfc6d9ccaa53cdec33077233971d80a`.

## Findings

<!-- ard:findings -->
- [ ] internal/reviewer: Loop.TickTimeout is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/reviewer:Loop.TickTimeout sev=medium -->
<!-- /ard:findings -->

## Details

<details><summary>internal/reviewer: Loop.TickTimeout is never run by tests</summary>

`Loop.TickTimeout` in `internal/reviewer/loop.go:154` (package `github.com/albertcbrown/ard/internal/reviewer`, exported).

- Statements run by the module's tests: 0 of 1
- Named by a test: yes

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/reviewer/loop.go`

</details>

