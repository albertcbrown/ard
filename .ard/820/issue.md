---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/merger

Issue #820, filed by the `missing-tests` scanner from `6791e777ce8dcaa60a2909a861559a6dd2951663`.

## Findings

<!-- ard:findings -->
- [ ] internal/merger: Loop.TickTimeout is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/merger:Loop.TickTimeout sev=medium -->
<!-- /ard:findings -->

## Details

<details><summary>internal/merger: Loop.TickTimeout is never run by tests</summary>

`Loop.TickTimeout` in `internal/merger/loop.go:146` (package `github.com/albertcbrown/ard/internal/merger`, exported).

- Statements run by the module's tests: 0 of 1
- Named by a test: yes

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/merger/loop.go`

</details>

