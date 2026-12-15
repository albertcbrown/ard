---
role: lint
status: done
attempt: 1
---
# lint: findings in staticcheck/S1024:internal/controller

Issue #1142, filed by the `lint` scanner from `8a78f8859c89fd5d89f3a44b6b27042d5fa01f05`.

## Findings

<!-- ard:findings -->
- [ ] staticcheck/S1024: should use time.Until instead of t.Sub(time.Now()) (internal/controller/scheduler_test.go) <!-- ard:fp=lint:staticcheck/S1024:internal/controller/scheduler_test.go:should%20use%20time.Until%20instead%20of%20t.Sub%28time.Now%28%29%29 sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>staticcheck/S1024: should use time.Until instead of t.Sub(time.Now()) (internal/controller/scheduler_test.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/S1024`
File: `internal/controller/scheduler_test.go`
Lines: 421, 426
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
S1024: should use time.Until instead of t.Sub(time.Now())
```

Source, line 421 (untrusted):
```text
		remaining := first.Sub(time.Now())
```

Files: `internal/controller/scheduler_test.go`

</details>

