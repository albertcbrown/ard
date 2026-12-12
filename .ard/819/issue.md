---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/effects

Issue #819, filed by the `missing-tests` scanner from `6791e777ce8dcaa60a2909a861559a6dd2951663`.

## Findings

<!-- ard:findings -->
- [ ] internal/effects: Live.AddBlockedBy is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/effects:Live.AddBlockedBy sev=medium -->
<!-- /ard:findings -->

## Details

<details><summary>internal/effects: Live.AddBlockedBy is never run by tests</summary>

`Live.AddBlockedBy` in `internal/effects/live.go:99` (package `github.com/albertcbrown/ard/internal/effects`, exported).

- Statements run by the module's tests: 0 of 5
- Named by a test: yes

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/effects/live.go`

</details>

