---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/costs

Issue #832, filed by the `lint` scanner from `7b392b3af345ed9f96099406d53bbbd968d5f7da`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'dr.Close' is not checked (internal/costs/costs_test.go) <!-- ard:fp=lint:errcheck:internal/costs/costs_test.go:Error%20return%20value%20of%20%60dr.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'e.st.Close' is not checked (internal/costs/costs_test.go) <!-- ard:fp=lint:errcheck:internal/costs/costs_test.go:Error%20return%20value%20of%20%60e.st.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'st.Close' is not checked (internal/costs/costs_test.go) <!-- ard:fp=lint:errcheck:internal/costs/costs_test.go:Error%20return%20value%20of%20%60st.Close%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'dr.Close' is not checked (internal/costs/costs_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/costs/costs_test.go`
Lines: 366
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `dr.Close` is not checked
```

Source, line 366 (untrusted):
```text
		t.Cleanup(func() { dr.Close() })
```

Files: `internal/costs/costs_test.go`

</details>

<details><summary>errcheck: Error return value of 'e.st.Close' is not checked (internal/costs/costs_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/costs/costs_test.go`
Lines: 405
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `e.st.Close` is not checked
```

Source, line 405 (untrusted):
```text
	e.st.Close()
```

Files: `internal/costs/costs_test.go`

</details>

<details><summary>errcheck: Error return value of 'st.Close' is not checked (internal/costs/costs_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/costs/costs_test.go`
Lines: 50
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `st.Close` is not checked
```

Source, line 50 (untrusted):
```text
	t.Cleanup(func() { st.Close() })
```

Files: `internal/costs/costs_test.go`

</details>

