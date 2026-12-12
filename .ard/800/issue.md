---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/servecmd

Issue #800, filed by the `missing-tests` scanner from `bcd2b8ac25238a7cfeb9aee1df89b89aa86bf4f1`.

## Findings

<!-- ard:findings -->
- [ ] internal/servecmd: jobInfoSource.CommittedLog is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/servecmd:jobInfoSource.CommittedLog sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/servecmd: jobInfoSource.CommittedLog is never run by tests</summary>

`jobInfoSource.CommittedLog` in `internal/servecmd/agentlog.go:25` (package `github.com/albertcbrown/ard/internal/servecmd`, unexported).

- Statements run by the module's tests: 0 of 7
- Named by a test: yes

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/servecmd/agentlog.go`

</details>

