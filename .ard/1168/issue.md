---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/keymap

Issue #1168, filed by the `missing-tests` scanner from `4fd5e82b1d0649d001a9c99e41fc76c28d88e398`.

## Findings

<!-- ard:findings -->
- [ ] internal/keymap: NewKeyMapAll has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/keymap:NewKeyMapAll sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/keymap: NewKeyMapAll has no test that calls it</summary>

`NewKeyMapAll` in `internal/keymap/keymap.go:489` (package `github.com/albertcbrown/ard/internal/keymap`, exported).

- Statements run by the module's tests: 6 of 6
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/keymap/keymap.go`

</details>

