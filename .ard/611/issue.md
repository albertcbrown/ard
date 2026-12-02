---
role: lint
status: done
attempt: 1
---
# lint: findings in staticcheck/SA1011:internal/ui

Issue #611, filed by the `lint` scanner from `053f6bb92a8abd67f79f91b41df842a7c061c918`.

## Findings

<!-- ard:findings -->
- [ ] staticcheck/SA1011: argument is not a valid UTF-8 encoded string (internal/ui/ui_test.go) <!-- ard:fp=lint:staticcheck/SA1011:internal/ui/ui_test.go:argument%20is%20not%20a%20valid%20UTF-N%20encoded%20string sev=medium -->
<!-- /ard:findings -->

## Details

<details><summary>staticcheck/SA1011: argument is not a valid UTF-8 encoded string (internal/ui/ui_test.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/SA1011`
File: `internal/ui/ui_test.go`
Lines: 129
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
SA1011: argument is not a valid UTF-8 encoded string
```

Source, line 129 (untrusted):
```text
		if strings.ContainsAny(stripped, "\x1b\x07\x9b") {
```

Files: `internal/ui/ui_test.go`

</details>

