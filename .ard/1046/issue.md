---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/reviewfix

Issue #1046, filed by the `lint` scanner from `b589d6a0a3f6d80dd6b54cd988633033d3537fcd`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'd.Close' is not checked (internal/reviewfix/harness_test.go) <!-- ard:fp=lint:errcheck:internal/reviewfix/harness_test.go:Error%20return%20value%20of%20%60d.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'st.Close' is not checked (internal/reviewfix/harness_test.go) <!-- ard:fp=lint:errcheck:internal/reviewfix/harness_test.go:Error%20return%20value%20of%20%60st.Close%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'd.Close' is not checked (internal/reviewfix/harness_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/reviewfix/harness_test.go`
Lines: 109
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `d.Close` is not checked
```

Source, line 109 (untrusted):
```text
		t.Cleanup(func() { d.Close() })
```

Files: `internal/reviewfix/harness_test.go`

</details>

<details><summary>errcheck: Error return value of 'st.Close' is not checked (internal/reviewfix/harness_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/reviewfix/harness_test.go`
Lines: 101
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `st.Close` is not checked
```

Source, line 101 (untrusted):
```text
	t.Cleanup(func() { st.Close() })
```

Files: `internal/reviewfix/harness_test.go`

</details>

