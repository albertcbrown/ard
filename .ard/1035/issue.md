---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/reaper

Issue #1035, filed by the `lint` scanner from `203e9b9bd5b17b9bdbb537809a0e4e110e4e218a`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'st.Close' is not checked (internal/reaper/finishwith_test.go) <!-- ard:fp=lint:errcheck:internal/reaper/finishwith_test.go:Error%20return%20value%20of%20%60st.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.RemoveAll' is not checked (internal/reaper/harness_test.go) <!-- ard:fp=lint:errcheck:internal/reaper/harness_test.go:Error%20return%20value%20of%20%60os.RemoveAll%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'st.Close' is not checked (internal/reaper/harness_test.go) <!-- ard:fp=lint:errcheck:internal/reaper/harness_test.go:Error%20return%20value%20of%20%60st.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/reaper/limit_test.go) <!-- ard:fp=lint:errcheck:internal/reaper/limit_test.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'st.Close' is not checked (internal/reaper/usage_test.go) <!-- ard:fp=lint:errcheck:internal/reaper/usage_test.go:Error%20return%20value%20of%20%60st.Close%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'st.Close' is not checked (internal/reaper/finishwith_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/reaper/finishwith_test.go`
Lines: 31, 65, 84
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `st.Close` is not checked
```

Source, line 31 (untrusted):
```text
	defer st.Close()
```

Files: `internal/reaper/finishwith_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.RemoveAll' is not checked (internal/reaper/harness_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/reaper/harness_test.go`
Lines: 82
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.RemoveAll` is not checked
```

Source, line 82 (untrusted):
```text
		os.RemoveAll(h.Worktree)
```

Files: `internal/reaper/harness_test.go`

</details>

<details><summary>errcheck: Error return value of 'st.Close' is not checked (internal/reaper/harness_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/reaper/harness_test.go`
Lines: 153
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `st.Close` is not checked
```

Source, line 153 (untrusted):
```text
	t.Cleanup(func() { st.Close() })
```

Files: `internal/reaper/harness_test.go`

</details>

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/reaper/limit_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/reaper/limit_test.go`
Lines: 29
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 29 (untrusted):
```text
	defer f.Close()
```

Files: `internal/reaper/limit_test.go`

</details>

<details><summary>errcheck: Error return value of 'st.Close' is not checked (internal/reaper/usage_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/reaper/usage_test.go`
Lines: 31
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `st.Close` is not checked
```

Source, line 31 (untrusted):
```text
	t.Cleanup(func() { st.Close() })
```

Files: `internal/reaper/usage_test.go`

</details>

