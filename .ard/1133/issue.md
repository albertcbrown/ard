---
role: lint
status: done
attempt: 1
---
# lint: findings in staticcheck/QF1006:internal/servecmd

Issue #1133, filed by the `lint` scanner from `8a78f8859c89fd5d89f3a44b6b27042d5fa01f05`.

## Findings

<!-- ard:findings -->
- [ ] staticcheck/QF1006: could lift into loop condition (internal/servecmd/serve_test.go) <!-- ard:fp=lint:staticcheck/QF1006:internal/servecmd/serve_test.go:could%20lift%20into%20loop%20condition sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>staticcheck/QF1006: could lift into loop condition (internal/servecmd/serve_test.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/QF1006`
File: `internal/servecmd/serve_test.go`
Lines: 124
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
QF1006: could lift into loop condition
```

Source, line 124 (untrusted):
```text
		if f.Pinned(1) {
```

Files: `internal/servecmd/serve_test.go`

</details>

