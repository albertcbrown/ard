---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/timefmt

Issue #842, filed by the `missing-tests` scanner from `045326acebe7b2878620c81b9dbaa4e160fbddc9`.

## Findings

<!-- ard:findings -->
- [ ] internal/timefmt: Zone.ShortSec has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/timefmt:Zone.ShortSec sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/timefmt: Zone.ShortSec has no test that calls it</summary>

`Zone.ShortSec` in `internal/timefmt/timefmt.go:77` (package `github.com/albertcbrown/ard/internal/timefmt`, exported).

- Statements run by the module's tests: 1 of 1
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/timefmt/timefmt.go`

</details>

