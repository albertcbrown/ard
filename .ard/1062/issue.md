---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/snapshot

Issue #1062, filed by the `lint` scanner from `78ad75ec0a8f3a0bf908b8dc7446c163e79759b3`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'st.Close' is not checked (internal/snapshot/eta_test.go) <!-- ard:fp=lint:errcheck:internal/snapshot/eta_test.go:Error%20return%20value%20of%20%60st.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'fmt.Sscanf' is not checked (internal/snapshot/mirror_helper_test.go) <!-- ard:fp=lint:errcheck:internal/snapshot/mirror_helper_test.go:Error%20return%20value%20of%20%60fmt.Sscanf%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'st.Close' is not checked (internal/snapshot/eta_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/snapshot/eta_test.go`
Lines: 162
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `st.Close` is not checked
```

Source, line 162 (untrusted):
```text
	t.Cleanup(func() { st.Close() })
```

Files: `internal/snapshot/eta_test.go`

</details>

<details><summary>errcheck: Error return value of 'fmt.Sscanf' is not checked (internal/snapshot/mirror_helper_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/snapshot/mirror_helper_test.go`
Lines: 73
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Sscanf` is not checked
```

Source, line 73 (untrusted):
```text
		fmt.Sscanf(name, "%d", &e.Number)
```

Files: `internal/snapshot/mirror_helper_test.go`

</details>

