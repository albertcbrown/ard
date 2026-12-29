---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/servecmd

Issue #1353, filed by the `missing-tests` scanner from `a064d81bc17301856d796a358ff7d8462d87a0bf`.

## Findings

<!-- ard:findings -->
- [ ] internal/servecmd: mirrorTicker.NoBackoff is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/servecmd:mirrorTicker.NoBackoff sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/servecmd: mirrorTicker.NoBackoff is never run by tests</summary>

`mirrorTicker.NoBackoff` in `internal/servecmd/mirror.go:136` (package `github.com/albertcbrown/ard/internal/servecmd`, unexported).

- Statements run by the module's tests: 0 of 1
- Named by a test: no

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/servecmd/mirror.go`

</details>

