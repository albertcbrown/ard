---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/github

Issue #614, filed by the `missing-tests` scanner from `d8c738b6a1ece5524c00a2d6cfa66520f3caa23a`.

## Findings

<!-- ard:findings -->
- [ ] internal/github: AppAuth.DiscoverInstallation is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/github:AppAuth.DiscoverInstallation sev=medium -->
- [ ] internal/github: DefaultAPIBaseURL is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/github:DefaultAPIBaseURL sev=medium -->
- [ ] internal/github: IsTransientToken has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/github:IsTransientToken sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/github: AppAuth.DiscoverInstallation is never run by tests</summary>

`AppAuth.DiscoverInstallation` in `internal/github/auth.go:331` (package `github.com/albertcbrown/ard/internal/github`, exported).

- Statements run by the module's tests: 0 of 2
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/github/auth.go`

</details>

<details><summary>internal/github: DefaultAPIBaseURL is never run by tests</summary>

`DefaultAPIBaseURL` in `internal/github/auth.go:337` (package `github.com/albertcbrown/ard/internal/github`, exported).

- Statements run by the module's tests: 0 of 1
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/github/auth.go`

</details>

<details><summary>internal/github: IsTransientToken has no test that calls it</summary>

`IsTransientToken` in `internal/github/auth.go:341` (package `github.com/albertcbrown/ard/internal/github`, exported).

- Statements run by the module's tests: 7 of 11
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/github/auth.go`

</details>

