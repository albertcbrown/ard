---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/scanner/stale

Issue #683, filed by the `missing-tests` scanner from `a7e22fad1bfc6d9ccaa53cdec33077233971d80a`.

## Findings

<!-- ard:findings -->
- [ ] internal/scanner/stale: Closer.Tick is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/scanner/stale:Closer.Tick sev=medium -->
<!-- /ard:findings -->

## Details

<details><summary>internal/scanner/stale: Closer.Tick is never run by tests</summary>

`Closer.Tick` in `internal/scanner/stale/stale.go:77` (package `github.com/albertcbrown/ard/internal/scanner/stale`, exported).

- Statements run by the module's tests: 0 of 1
- Named by a test: yes

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/scanner/stale/stale.go`

</details>

