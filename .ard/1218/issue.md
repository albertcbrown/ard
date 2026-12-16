---
role: lint
status: done
attempt: 1
---
# lint: findings in unused:internal/reaper

Issue #1218, filed by the `lint` scanner from `519eee4a8620f58434413435422be8bdb4aa4ef4`.

## Findings

<!-- ard:findings -->
- [ ] unused: func asRole is unused (internal/reaper/harness_test.go) <!-- ard:fp=lint:unused:internal/reaper/harness_test.go:func%20asRole%20is%20unused sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>unused: func asRole is unused (internal/reaper/harness_test.go)</summary>

Linter: `unused`   Rule: `unused`
File: `internal/reaper/harness_test.go`
Lines: 272
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
func asRole is unused
```

Source, line 272 (untrusted):
```text
func asRole(stage, role string) jobOpt     { return func(s *jobSpec) { s.stage, s.role = stage, role } }
```

Files: `internal/reaper/harness_test.go`

</details>

