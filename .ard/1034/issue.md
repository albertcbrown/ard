---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/prwatch

Issue #1034, filed by the `lint` scanner from `203e9b9bd5b17b9bdbb537809a0e4e110e4e218a`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'd.Close' is not checked (internal/prwatch/harness_test.go) <!-- ard:fp=lint:errcheck:internal/prwatch/harness_test.go:Error%20return%20value%20of%20%60d.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'st.Close' is not checked (internal/prwatch/harness_test.go) <!-- ard:fp=lint:errcheck:internal/prwatch/harness_test.go:Error%20return%20value%20of%20%60st.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'fresh.Close' is not checked (internal/prwatch/watch_test.go) <!-- ard:fp=lint:errcheck:internal/prwatch/watch_test.go:Error%20return%20value%20of%20%60fresh.Close%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'd.Close' is not checked (internal/prwatch/harness_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/prwatch/harness_test.go`
Lines: 132
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `d.Close` is not checked
```

Source, line 132 (untrusted):
```text
		t.Cleanup(func() { d.Close() })
```

Files: `internal/prwatch/harness_test.go`

</details>

<details><summary>errcheck: Error return value of 'st.Close' is not checked (internal/prwatch/harness_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/prwatch/harness_test.go`
Lines: 124
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `st.Close` is not checked
```

Source, line 124 (untrusted):
```text
	t.Cleanup(func() { st.Close() })
```

Files: `internal/prwatch/harness_test.go`

</details>

<details><summary>errcheck: Error return value of 'fresh.Close' is not checked (internal/prwatch/watch_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/prwatch/watch_test.go`
Lines: 137
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fresh.Close` is not checked
```

Source, line 137 (untrusted):
```text
		t.Cleanup(func() { fresh.Close() })
```

Files: `internal/prwatch/watch_test.go`

</details>

