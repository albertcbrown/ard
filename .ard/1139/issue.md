---
role: lint
status: done
attempt: 1
---
# lint: findings in staticcheck/QF1012:internal/closeout

Issue #1139, filed by the `lint` scanner from `8a78f8859c89fd5d89f3a44b6b27042d5fa01f05`.

## Findings

<!-- ard:findings -->
- [ ] staticcheck/QF1012: Use fmt.Fprintf(...) instead of WriteString(fmt.Sprintf(...)) (internal/closeout/cause_test.go) <!-- ard:fp=lint:staticcheck/QF1012:internal/closeout/cause_test.go:Use%20fmt.Fprintf%28...%29%20instead%20of%20WriteString%28fmt.Sprintf%28...%29%29 sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>staticcheck/QF1012: Use fmt.Fprintf(...) instead of WriteString(fmt.Sprintf(...)) (internal/closeout/cause_test.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/QF1012`
File: `internal/closeout/cause_test.go`
Lines: 31
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
QF1012: Use fmt.Fprintf(...) instead of WriteString(fmt.Sprintf(...))
```

Source, line 31 (untrusted):
```text
		b.WriteString(fmt.Sprintf("step %02d\n", i))
```

Files: `internal/closeout/cause_test.go`

</details>

