---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/ui

Issue #844, filed by the `missing-tests` scanner from `045326acebe7b2878620c81b9dbaa4e160fbddc9`.

## Findings

<!-- ard:findings -->
- [ ] internal/ui: utf8Locale is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/ui:utf8Locale sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/ui: utf8Locale is never run by tests</summary>

`utf8Locale` in `internal/ui/glyph.go:9` (package `github.com/albertcbrown/ard/internal/ui`, unexported).

- Statements run by the module's tests: 0 of 5
- Named by a test: no

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/ui/glyph.go`

</details>

