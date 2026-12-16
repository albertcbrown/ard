---
role: lint
status: done
attempt: 1
---
# lint: findings in staticcheck/S1002:internal/agent/claude

Issue #1140, filed by the `lint` scanner from `8a78f8859c89fd5d89f3a44b6b27042d5fa01f05`.

## Findings

<!-- ard:findings -->
- [ ] staticcheck/S1002: should omit comparison to bool constant, can be simplified to !a.resetsAt.IsZero() (internal/agent/claude/parse.go) <!-- ard:fp=lint:staticcheck/S1002:internal/agent/claude/parse.go:should%20omit%20comparison%20to%20bool%20constant,%20can%20be%20simplified%20to%20%21a.resetsAt.IsZero%28%29 sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>staticcheck/S1002: should omit comparison to bool constant, can be simplified to !a.resetsAt.IsZero() (internal/agent/claude/parse.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/S1002`
File: `internal/agent/claude/parse.go`
Lines: 207
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
S1002: should omit comparison to bool constant, can be simplified to !a.resetsAt.IsZero()
```

Source, line 207 (untrusted):
```text
	if i.ErrorCode == "credits_required" || a.resetsAt.IsZero() == false || a.typed.scope != "" {
```

Files: `internal/agent/claude/parse.go`

</details>

