---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/reviewer

Issue #1045, filed by the `lint` scanner from `b589d6a0a3f6d80dd6b54cd988633033d3537fcd`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'rc.Close' is not checked (internal/reviewer/aid.go) <!-- ard:fp=lint:errcheck:internal/reviewer/aid.go:Error%20return%20value%20of%20%60rc.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'd.Close' is not checked (internal/reviewer/harness_test.go) <!-- ard:fp=lint:errcheck:internal/reviewer/harness_test.go:Error%20return%20value%20of%20%60d.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'st.Close' is not checked (internal/reviewer/harness_test.go) <!-- ard:fp=lint:errcheck:internal/reviewer/harness_test.go:Error%20return%20value%20of%20%60st.Close%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'rc.Close' is not checked (internal/reviewer/aid.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/reviewer/aid.go`
Lines: 141
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `rc.Close` is not checked
```

Source, line 141 (untrusted):
```text
	defer rc.Close()
```

Files: `internal/reviewer/aid.go`

</details>

<details><summary>errcheck: Error return value of 'd.Close' is not checked (internal/reviewer/harness_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/reviewer/harness_test.go`
Lines: 276
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `d.Close` is not checked
```

Source, line 276 (untrusted):
```text
		t.Cleanup(func() { d.Close() })
```

Files: `internal/reviewer/harness_test.go`

</details>

<details><summary>errcheck: Error return value of 'st.Close' is not checked (internal/reviewer/harness_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/reviewer/harness_test.go`
Lines: 268
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `st.Close` is not checked
```

Source, line 268 (untrusted):
```text
	t.Cleanup(func() { st.Close() })
```

Files: `internal/reviewer/harness_test.go`

</details>

