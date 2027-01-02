---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/operator

Issue #1446, filed by the `missing-tests` scanner from `7679e39e995dae0613451170925768976d604a03`.

## Findings

<!-- ard:findings -->
- [ ] internal/operator: Feed.fail is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/operator:Feed.fail sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/operator: Feed.fail is never run by tests</summary>

`Feed.fail` in `internal/operator/feed.go:148` (package `github.com/albertcbrown/ard/internal/operator`, unexported).

- Statements run by the module's tests: 0 of 12
- Named by a test: yes

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/operator/feed.go`

</details>

