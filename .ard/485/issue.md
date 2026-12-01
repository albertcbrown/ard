---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/config

Issue #485, filed by the `missing-tests` scanner from `8ef8fdd5ef5962382179d6d32c8be7eaf71e2172`.

## Findings

<!-- ard:findings -->
- [ ] internal/config: TokenCount.MarshalYAML is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/config:TokenCount.MarshalYAML sev=medium -->
- [ ] internal/config: TokenCount.String is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/config:TokenCount.String sev=medium -->
- [ ] internal/config: LabelRunes has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/config:LabelRunes sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/config: TokenCount.MarshalYAML is never run by tests</summary>

`TokenCount.MarshalYAML` in `internal/config/tokens.go:86` (package `github.com/albertcbrown/ard/internal/config`, exported).

- Statements run by the module's tests: 0 of 1
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/config/tokens.go`

</details>

<details><summary>internal/config: TokenCount.String is never run by tests</summary>

`TokenCount.String` in `internal/config/tokens.go:62` (package `github.com/albertcbrown/ard/internal/config`, exported).

- Statements run by the module's tests: 0 of 1
- Named by a test: yes

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/config/tokens.go`

</details>

<details><summary>internal/config: LabelRunes has no test that calls it</summary>

`LabelRunes` in `internal/config/defaults.go:266` (package `github.com/albertcbrown/ard/internal/config`, exported).

- Statements run by the module's tests: 1 of 1
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/config/defaults.go`

</details>

