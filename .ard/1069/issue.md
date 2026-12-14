---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/worker

Issue #1069, filed by the `lint` scanner from `78ad75ec0a8f3a0bf908b8dc7446c163e79759b3`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'os.RemoveAll' is not checked (internal/worker/cleanmerge.go) <!-- ard:fp=lint:errcheck:internal/worker/cleanmerge.go:Error%20return%20value%20of%20%60os.RemoveAll%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/worker/conflict.go) <!-- ard:fp=lint:errcheck:internal/worker/conflict.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'root.Close' is not checked (internal/worker/conflict.go) <!-- ard:fp=lint:errcheck:internal/worker/conflict.go:Error%20return%20value%20of%20%60root.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'root.Close' is not checked (internal/worker/conflict_test.go) <!-- ard:fp=lint:errcheck:internal/worker/conflict_test.go:Error%20return%20value%20of%20%60root.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/worker/facts.go) <!-- ard:fp=lint:errcheck:internal/worker/facts.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'root.Close' is not checked (internal/worker/facts.go) <!-- ard:fp=lint:errcheck:internal/worker/facts.go:Error%20return%20value%20of%20%60root.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'snap.Close' is not checked (internal/worker/facts.go) <!-- ard:fp=lint:errcheck:internal/worker/facts.go:Error%20return%20value%20of%20%60snap.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'd.Close' is not checked (internal/worker/harness_test.go) <!-- ard:fp=lint:errcheck:internal/worker/harness_test.go:Error%20return%20value%20of%20%60d.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'st.Close' is not checked (internal/worker/harness_test.go) <!-- ard:fp=lint:errcheck:internal/worker/harness_test.go:Error%20return%20value%20of%20%60st.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'd.Close' is not checked (internal/worker/run.go) <!-- ard:fp=lint:errcheck:internal/worker/run.go:Error%20return%20value%20of%20%60d.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/worker/run.go) <!-- ard:fp=lint:errcheck:internal/worker/run.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.RemoveAll' is not checked (internal/worker/run.go) <!-- ard:fp=lint:errcheck:internal/worker/run.go:Error%20return%20value%20of%20%60os.RemoveAll%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'root.Close' is not checked (internal/worker/run.go) <!-- ard:fp=lint:errcheck:internal/worker/run.go:Error%20return%20value%20of%20%60root.Close%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'os.RemoveAll' is not checked (internal/worker/cleanmerge.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/worker/cleanmerge.go`
Lines: 36
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.RemoveAll` is not checked
```

Source, line 36 (untrusted):
```text
		defer os.RemoveAll(stage)
```

Files: `internal/worker/cleanmerge.go`

</details>

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/worker/conflict.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/worker/conflict.go`
Lines: 154
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 154 (untrusted):
```text
		f.Close()
```

Files: `internal/worker/conflict.go`

</details>

<details><summary>errcheck: Error return value of 'root.Close' is not checked (internal/worker/conflict.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/worker/conflict.go`
Lines: 196
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `root.Close` is not checked
```

Source, line 196 (untrusted):
```text
	defer root.Close()
```

Files: `internal/worker/conflict.go`

</details>

<details><summary>errcheck: Error return value of 'root.Close' is not checked (internal/worker/conflict_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/worker/conflict_test.go`
Lines: 24
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `root.Close` is not checked
```

Source, line 24 (untrusted):
```text
	defer root.Close()
```

Files: `internal/worker/conflict_test.go`

</details>

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/worker/facts.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/worker/facts.go`
Lines: 123
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 123 (untrusted):
```text
	defer f.Close()
```

Files: `internal/worker/facts.go`

</details>

<details><summary>errcheck: Error return value of 'root.Close' is not checked (internal/worker/facts.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/worker/facts.go`
Lines: 73
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `root.Close` is not checked
```

Source, line 73 (untrusted):
```text
	defer root.Close()
```

Files: `internal/worker/facts.go`

</details>

<details><summary>errcheck: Error return value of 'snap.Close' is not checked (internal/worker/facts.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/worker/facts.go`
Lines: 43
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `snap.Close` is not checked
```

Source, line 43 (untrusted):
```text
	defer snap.Close()
```

Files: `internal/worker/facts.go`

</details>

<details><summary>errcheck: Error return value of 'd.Close' is not checked (internal/worker/harness_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/worker/harness_test.go`
Lines: 328
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `d.Close` is not checked
```

Source, line 328 (untrusted):
```text
		t.Cleanup(func() { d.Close() })
```

Files: `internal/worker/harness_test.go`

</details>

<details><summary>errcheck: Error return value of 'st.Close' is not checked (internal/worker/harness_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/worker/harness_test.go`
Lines: 320
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `st.Close` is not checked
```

Source, line 320 (untrusted):
```text
	t.Cleanup(func() { st.Close() })
```

Files: `internal/worker/harness_test.go`

</details>

<details><summary>errcheck: Error return value of 'd.Close' is not checked (internal/worker/run.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/worker/run.go`
Lines: 516
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `d.Close` is not checked
```

Source, line 516 (untrusted):
```text
		defer d.Close()
```

Files: `internal/worker/run.go`

</details>

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/worker/run.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/worker/run.go`
Lines: 553, 917
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 553 (untrusted):
```text
	defer f.Close()
```

Files: `internal/worker/run.go`

</details>

<details><summary>errcheck: Error return value of 'os.RemoveAll' is not checked (internal/worker/run.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/worker/run.go`
Lines: 705
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.RemoveAll` is not checked
```

Source, line 705 (untrusted):
```text
		defer os.RemoveAll(stage)
```

Files: `internal/worker/run.go`

</details>

<details><summary>errcheck: Error return value of 'root.Close' is not checked (internal/worker/run.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/worker/run.go`
Lines: 497, 544
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `root.Close` is not checked
```

Source, line 497 (untrusted):
```text
	defer root.Close()
```

Files: `internal/worker/run.go`

</details>

