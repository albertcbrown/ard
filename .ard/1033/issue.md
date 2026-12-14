---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/merger

Issue #1033, filed by the `lint` scanner from `203e9b9bd5b17b9bdbb537809a0e4e110e4e218a`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'd.Close' is not checked (internal/merger/harness_test.go) <!-- ard:fp=lint:errcheck:internal/merger/harness_test.go:Error%20return%20value%20of%20%60d.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'h.logs.Write' is not checked (internal/merger/harness_test.go) <!-- ard:fp=lint:errcheck:internal/merger/harness_test.go:Error%20return%20value%20of%20%60h.logs.Write%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'st.Close' is not checked (internal/merger/harness_test.go) <!-- ard:fp=lint:errcheck:internal/merger/harness_test.go:Error%20return%20value%20of%20%60st.Close%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'd.Close' is not checked (internal/merger/harness_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/merger/harness_test.go`
Lines: 97
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `d.Close` is not checked
```

Source, line 97 (untrusted):
```text
		t.Cleanup(func() { d.Close() })
```

Files: `internal/merger/harness_test.go`

</details>

<details><summary>errcheck: Error return value of 'h.logs.Write' is not checked (internal/merger/harness_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/merger/harness_test.go`
Lines: 226
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `h.logs.Write` is not checked
```

Source, line 226 (untrusted):
```text
	h.logs.Write([]byte(out))
```

Files: `internal/merger/harness_test.go`

</details>

<details><summary>errcheck: Error return value of 'st.Close' is not checked (internal/merger/harness_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/merger/harness_test.go`
Lines: 90
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `st.Close` is not checked
```

Source, line 90 (untrusted):
```text
	t.Cleanup(func() { st.Close() })
```

Files: `internal/merger/harness_test.go`

</details>

