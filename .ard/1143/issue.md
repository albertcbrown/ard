---
role: lint
status: done
attempt: 1
---
# lint: findings in staticcheck/ST1008:internal/configcmd

Issue #1143, filed by the `lint` scanner from `8a78f8859c89fd5d89f3a44b6b27042d5fa01f05`.

## Findings

<!-- ard:findings -->
- [ ] staticcheck/ST1008: error should be returned as the last argument (internal/configcmd/config_test.go) <!-- ard:fp=lint:staticcheck/ST1008:internal/configcmd/config_test.go:error%20should%20be%20returned%20as%20the%20last%20argument sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>staticcheck/ST1008: error should be returned as the last argument (internal/configcmd/config_test.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/ST1008`
File: `internal/configcmd/config_test.go`
Lines: 385
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
ST1008: error should be returned as the last argument
```

Source, line 385 (untrusted):
```text
	run := func() (error, string, string) {
```

Files: `internal/configcmd/config_test.go`

</details>

