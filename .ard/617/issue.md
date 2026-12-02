---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/github/fake

Issue #617, filed by the `missing-tests` scanner from `d8c738b6a1ece5524c00a2d6cfa66520f3caa23a`.

## Findings

<!-- ard:findings -->
- [ ] internal/github/fake: Fake.ListPRFiles is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/github/fake:Fake.ListPRFiles sev=medium -->
- [ ] internal/github/fake: Fake.SetPRFiles is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/github/fake:Fake.SetPRFiles sev=medium -->
<!-- /ard:findings -->

## Details

<details><summary>internal/github/fake: Fake.ListPRFiles is never run by tests</summary>

`Fake.ListPRFiles` in `internal/github/fake/fake.go:688` (package `github.com/albertcbrown/ard/internal/github/fake`, exported).

- Statements run by the module's tests: 0 of 8
- Named by a test: yes

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/github/fake/fake.go`

</details>

<details><summary>internal/github/fake: Fake.SetPRFiles is never run by tests</summary>

`Fake.SetPRFiles` in `internal/github/fake/fake.go:187` (package `github.com/albertcbrown/ard/internal/github/fake`, exported).

- Statements run by the module's tests: 0 of 3
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/github/fake/fake.go`

</details>

