---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/triage

Issue #1067, filed by the `lint` scanner from `78ad75ec0a8f3a0bf908b8dc7446c163e79759b3`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'd.Close' is not checked (internal/triage/harness_test.go) <!-- ard:fp=lint:errcheck:internal/triage/harness_test.go:Error%20return%20value%20of%20%60d.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'st.Close' is not checked (internal/triage/harness_test.go) <!-- ard:fp=lint:errcheck:internal/triage/harness_test.go:Error%20return%20value%20of%20%60st.Close%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'd.Close' is not checked (internal/triage/harness_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/triage/harness_test.go`
Lines: 229
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `d.Close` is not checked
```

Source, line 229 (untrusted):
```text
		t.Cleanup(func() { d.Close() })
```

Files: `internal/triage/harness_test.go`

</details>

<details><summary>errcheck: Error return value of 'st.Close' is not checked (internal/triage/harness_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/triage/harness_test.go`
Lines: 221
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `st.Close` is not checked
```

Source, line 221 (untrusted):
```text
	t.Cleanup(func() { st.Close() })
```

Files: `internal/triage/harness_test.go`

</details>

