---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/worker

Issue #1426, filed by the `missing-tests` scanner from `e3961dfb3a406e6644badd8a18570ec00b9ec3d7`.

## Findings

<!-- ard:findings -->
- [ ] internal/worker: quoteEach is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/worker:quoteEach sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/worker: quoteEach is never run by tests</summary>

`quoteEach` in `internal/worker/pr.go:124` (package `github.com/albertcbrown/ard/internal/worker`, unexported).

- Statements run by the module's tests: 0 of 4
- Named by a test: no

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/worker/pr.go`

</details>

