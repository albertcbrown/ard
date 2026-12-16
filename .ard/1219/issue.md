---
role: lint
status: done
attempt: 1
---
# lint: findings in unused:internal/scanner

Issue #1219, filed by the `lint` scanner from `519eee4a8620f58434413435422be8bdb4aa4ef4`.

## Findings

<!-- ard:findings -->
- [ ] unused: func (*harness).openIssues is unused (internal/scanner/harness_test.go) <!-- ard:fp=lint:unused:internal/scanner/harness_test.go:func%20%28%2Aharness%29.openIssues%20is%20unused sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>unused: func (*harness).openIssues is unused (internal/scanner/harness_test.go)</summary>

Linter: `unused`   Rule: `unused`
File: `internal/scanner/harness_test.go`
Lines: 192
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
func (*harness).openIssues is unused
```

Source, line 192 (untrusted):
```text
func (h *harness) openIssues() []github.Issue {
```

Files: `internal/scanner/harness_test.go`

</details>

