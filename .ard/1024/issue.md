---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/limits/notify

Issue #1024, filed by the `lint` scanner from `fa5f853dce1cb2029dd56640aff14d101dfe921e`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'dr.Close' is not checked (internal/limits/notify/notify_test.go) <!-- ard:fp=lint:errcheck:internal/limits/notify/notify_test.go:Error%20return%20value%20of%20%60dr.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'st.Close' is not checked (internal/limits/notify/notify_test.go) <!-- ard:fp=lint:errcheck:internal/limits/notify/notify_test.go:Error%20return%20value%20of%20%60st.Close%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'dr.Close' is not checked (internal/limits/notify/notify_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/limits/notify/notify_test.go`
Lines: 268
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `dr.Close` is not checked
```

Source, line 268 (untrusted):
```text
	defer dr.Close()
```

Files: `internal/limits/notify/notify_test.go`

</details>

<details><summary>errcheck: Error return value of 'st.Close' is not checked (internal/limits/notify/notify_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/limits/notify/notify_test.go`
Lines: 77
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `st.Close` is not checked
```

Source, line 77 (untrusted):
```text
	t.Cleanup(func() { st.Close() })
```

Files: `internal/limits/notify/notify_test.go`

</details>

