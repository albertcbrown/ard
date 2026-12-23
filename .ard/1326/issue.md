---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/github/fake

Issue #1326, filed by the `missing-tests` scanner from `419379e332dbc338f655b85f7c5e0709d6a3b215`.

## Findings

<!-- ard:findings -->
- [ ] internal/github/fake: Fake.PeekBlockedBy has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/github/fake:Fake.PeekBlockedBy sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/github/fake: Fake.PeekBlockedBy has no test that calls it</summary>

`Fake.PeekBlockedBy` in `internal/github/fake/fake.go:676` (package `github.com/albertcbrown/ard/internal/github/fake`, exported).

- Statements run by the module's tests: 7 of 7
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/github/fake/fake.go`

</details>

