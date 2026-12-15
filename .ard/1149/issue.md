---
role: lint
status: done
attempt: 1
---
# lint: findings in unused:internal/controller

Issue #1149, filed by the `lint` scanner from `8a78f8859c89fd5d89f3a44b6b27042d5fa01f05`.

## Findings

<!-- ard:findings -->
- [ ] unused: func hasStage is unused (internal/controller/approvals.go) <!-- ard:fp=lint:unused:internal/controller/approvals.go:func%20hasStage%20is%20unused sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>unused: func hasStage is unused (internal/controller/approvals.go)</summary>

Linter: `unused`   Rule: `unused`
File: `internal/controller/approvals.go`
Lines: 111
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
func hasStage is unused
```

Source, line 111 (untrusted):
```text
func hasStage(ls []string, s labels.Stage) bool {
```

Files: `internal/controller/approvals.go`

</details>

