---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/servecmd

Issue #1327, filed by the `missing-tests` scanner from `419379e332dbc338f655b85f7c5e0709d6a3b215`.

## Findings

<!-- ard:findings -->
- [ ] internal/servecmd: lazyGate.MissedCount is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/servecmd:lazyGate.MissedCount sev=low -->
- [ ] internal/servecmd: lazyGate.Ready is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/servecmd:lazyGate.Ready sev=low -->
- [ ] internal/servecmd: lazyGate.Summarize is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/servecmd:lazyGate.Summarize sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/servecmd: lazyGate.MissedCount is never run by tests</summary>

`lazyGate.MissedCount` in `internal/servecmd/limitsnotify.go:28` (package `github.com/albertcbrown/ard/internal/servecmd`, unexported).

- Statements run by the module's tests: 0 of 3
- Named by a test: yes

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/servecmd/limitsnotify.go`

</details>

<details><summary>internal/servecmd: lazyGate.Ready is never run by tests</summary>

`lazyGate.Ready` in `internal/servecmd/limitsnotify.go:16` (package `github.com/albertcbrown/ard/internal/servecmd`, unexported).

- Statements run by the module's tests: 0 of 2
- Named by a test: yes

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/servecmd/limitsnotify.go`

</details>

<details><summary>internal/servecmd: lazyGate.Summarize is never run by tests</summary>

`lazyGate.Summarize` in `internal/servecmd/limitsnotify.go:21` (package `github.com/albertcbrown/ard/internal/servecmd`, unexported).

- Statements run by the module's tests: 0 of 3
- Named by a test: yes

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/servecmd/limitsnotify.go`

</details>

