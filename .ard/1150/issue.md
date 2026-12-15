---
role: lint
status: done
attempt: 1
---
# lint: findings in unused:internal/executor/local

Issue #1150, filed by the `lint` scanner from `8a78f8859c89fd5d89f3a44b6b27042d5fa01f05`.

## Findings

<!-- ard:findings -->
- [ ] unused: type gitRunner is unused (internal/executor/local/git.go) <!-- ard:fp=lint:unused:internal/executor/local/git.go:type%20gitRunner%20is%20unused sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>unused: type gitRunner is unused (internal/executor/local/git.go)</summary>

Linter: `unused`   Rule: `unused`
File: `internal/executor/local/git.go`
Lines: 22
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
type gitRunner is unused
```

Source, line 22 (untrusted):
```text
type gitRunner = workspace.Git
```

Files: `internal/executor/local/git.go`

</details>

