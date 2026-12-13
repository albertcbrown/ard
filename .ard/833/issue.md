---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/deps

Issue #833, filed by the `lint` scanner from `7b392b3af345ed9f96099406d53bbbd968d5f7da`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'st.Close' is not checked (internal/deps/deps_test.go) <!-- ard:fp=lint:errcheck:internal/deps/deps_test.go:Error%20return%20value%20of%20%60st.Close%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'st.Close' is not checked (internal/deps/deps_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/deps/deps_test.go`
Lines: 149
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `st.Close` is not checked
```

Source, line 149 (untrusted):
```text
	t.Cleanup(func() { st.Close() })
```

Files: `internal/deps/deps_test.go`

</details>

