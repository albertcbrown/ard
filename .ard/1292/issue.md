---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/servecmd

Issue #1292, filed by the `missing-tests` scanner from `9fb9f17b808aafbb16adec8486836cd2113557f1`.

## Findings

<!-- ard:findings -->
- [ ] internal/servecmd: hasARDLabel is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/servecmd:hasARDLabel sev=low -->
- [ ] internal/servecmd: wantPRDetail is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/servecmd:wantPRDetail sev=low -->
- [ ] internal/servecmd: wiring.diskDenied is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/servecmd:wiring.diskDenied sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/servecmd: hasARDLabel is never run by tests</summary>

`hasARDLabel` in `internal/servecmd/triage.go:114` (package `github.com/albertcbrown/ard/internal/servecmd`, unexported).

- Statements run by the module's tests: 0 of 4
- Named by a test: no

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/servecmd/triage.go`

</details>

<details><summary>internal/servecmd: wantPRDetail is never run by tests</summary>

`wantPRDetail` in `internal/servecmd/mirror.go:42` (package `github.com/albertcbrown/ard/internal/servecmd`, unexported).

- Statements run by the module's tests: 0 of 6
- Named by a test: no

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/servecmd/mirror.go`

</details>

<details><summary>internal/servecmd: wiring.diskDenied is never run by tests</summary>

`wiring.diskDenied` in `internal/servecmd/disknotice.go:29` (package `github.com/albertcbrown/ard/internal/servecmd`, unexported).

- Statements run by the module's tests: 0 of 1
- Named by a test: no

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/servecmd/disknotice.go`

</details>

