---
role: lint
status: done
attempt: 1
---
# lint: findings in staticcheck/ST1023:internal/github

Issue #1147, filed by the `lint` scanner from `8a78f8859c89fd5d89f3a44b6b27042d5fa01f05`.

## Findings

<!-- ard:findings -->
- [ ] staticcheck/ST1023: should omit type time.Duration from declaration; it will be inferred from the right-hand side (internal/github/transport.go) <!-- ard:fp=lint:staticcheck/ST1023:internal/github/transport.go:should%20omit%20type%20time.Duration%20from%20declaration%3B%20it%20will%20be%20inferred%20from%20the%20right-hand%20side sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>staticcheck/ST1023: should omit type time.Duration from declaration; it will be inferred from the right-hand side (internal/github/transport.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/ST1023`
File: `internal/github/transport.go`
Lines: 233
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
ST1023: should omit type time.Duration from declaration; it will be inferred from the right-hand side
```

Source, line 233 (untrusted):
```text
	var serverBackoff time.Duration = time.Second
```

Files: `internal/github/transport.go`

</details>

