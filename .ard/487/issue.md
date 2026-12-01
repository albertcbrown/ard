---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/executor/kube/api

Issue #487, filed by the `missing-tests` scanner from `8ef8fdd5ef5962382179d6d32c8be7eaf71e2172`.

## Findings

<!-- ard:findings -->
- [ ] internal/executor/kube/api: StatusError.Error is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/executor/kube/api:StatusError.Error sev=medium -->
<!-- /ard:findings -->

## Details

<details><summary>internal/executor/kube/api: StatusError.Error is never run by tests</summary>

`StatusError.Error` in `internal/executor/kube/api/client.go:24` (package `github.com/albertcbrown/ard/internal/executor/kube/api`, exported).

- Statements run by the module's tests: 0 of 1
- Named by a test: yes

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/executor/kube/api/client.go`

</details>

