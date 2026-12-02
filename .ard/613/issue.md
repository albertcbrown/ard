---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/budget

Issue #613, filed by the `lint` scanner from `053f6bb92a8abd67f79f91b41df842a7c061c918`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'st.Close' is not checked (internal/budget/notice_test.go) <!-- ard:fp=lint:errcheck:internal/budget/notice_test.go:Error%20return%20value%20of%20%60st.Close%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'st.Close' is not checked (internal/budget/notice_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/budget/notice_test.go`
Lines: 63
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `st.Close` is not checked
```

Source, line 63 (untrusted):
```text
	t.Cleanup(func() { st.Close() })
```

Files: `internal/budget/notice_test.go`

</details>

