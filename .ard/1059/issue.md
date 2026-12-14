---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/servecmd

Issue #1059, filed by the `lint` scanner from `78ad75ec0a8f3a0bf908b8dc7446c163e79759b3`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'reg.Close' is not checked (internal/servecmd/adopt_test.go) <!-- ard:fp=lint:errcheck:internal/servecmd/adopt_test.go:Error%20return%20value%20of%20%60reg.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'st.Close' is not checked (internal/servecmd/budget_test.go) <!-- ard:fp=lint:errcheck:internal/servecmd/budget_test.go:Error%20return%20value%20of%20%60st.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'fmt.Fprint' is not checked (internal/servecmd/cfgloader.go) <!-- ard:fp=lint:errcheck:internal/servecmd/cfgloader.go:Error%20return%20value%20of%20%60fmt.Fprint%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.RemoveAll' is not checked (internal/servecmd/clone.go) <!-- ard:fp=lint:errcheck:internal/servecmd/clone.go:Error%20return%20value%20of%20%60os.RemoveAll%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.WriteFile' is not checked (internal/servecmd/clone_test.go) <!-- ard:fp=lint:errcheck:internal/servecmd/clone_test.go:Error%20return%20value%20of%20%60os.WriteFile%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value is not checked (internal/servecmd/connect_test.go) <!-- ard:fp=lint:errcheck:internal/servecmd/connect_test.go:Error%20return%20value%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'c.BudgetDown' is not checked (internal/servecmd/controls_test.go) <!-- ard:fp=lint:errcheck:internal/servecmd/controls_test.go:Error%20return%20value%20of%20%60c.BudgetDown%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'c.BudgetUp' is not checked (internal/servecmd/controls_test.go) <!-- ard:fp=lint:errcheck:internal/servecmd/controls_test.go:Error%20return%20value%20of%20%60c.BudgetUp%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'st.Close' is not checked (internal/servecmd/hostcpu_test.go) <!-- ard:fp=lint:errcheck:internal/servecmd/hostcpu_test.go:Error%20return%20value%20of%20%60st.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'again.Release' is not checked (internal/servecmd/isolation_test.go) <!-- ard:fp=lint:errcheck:internal/servecmd/isolation_test.go:Error%20return%20value%20of%20%60again.Release%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'cd.Release' is not checked (internal/servecmd/isolation_test.go) <!-- ard:fp=lint:errcheck:internal/servecmd/isolation_test.go:Error%20return%20value%20of%20%60cd.Release%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 's.Close' is not checked (internal/servecmd/jobinfo_test.go) <!-- ard:fp=lint:errcheck:internal/servecmd/jobinfo_test.go:Error%20return%20value%20of%20%60s.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/servecmd/limits_test.go) <!-- ard:fp=lint:errcheck:internal/servecmd/limits_test.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/servecmd/reaping.go) <!-- ard:fp=lint:errcheck:internal/servecmd/reaping.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'st.Close' is not checked (internal/servecmd/reaping_test.go) <!-- ard:fp=lint:errcheck:internal/servecmd/reaping_test.go:Error%20return%20value%20of%20%60st.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value is not checked (internal/servecmd/rebuild.go) <!-- ard:fp=lint:errcheck:internal/servecmd/rebuild.go:Error%20return%20value%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'db.Close' is not checked (internal/servecmd/rebuild.go) <!-- ard:fp=lint:errcheck:internal/servecmd/rebuild.go:Error%20return%20value%20of%20%60db.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/servecmd/rebuild.go) <!-- ard:fp=lint:errcheck:internal/servecmd/rebuild.go:Error%20return%20value%20of%20%60fmt.Fprintf%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'fmt.Fprintln' is not checked (internal/servecmd/rebuild.go) <!-- ard:fp=lint:errcheck:internal/servecmd/rebuild.go:Error%20return%20value%20of%20%60fmt.Fprintln%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'leader.Release' is not checked (internal/servecmd/rebuild.go) <!-- ard:fp=lint:errcheck:internal/servecmd/rebuild.go:Error%20return%20value%20of%20%60leader.Release%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'reg.Close' is not checked (internal/servecmd/adopt_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/adopt_test.go`
Lines: 112
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `reg.Close` is not checked
```

Source, line 112 (untrusted):
```text
	defer reg.Close()
```

Files: `internal/servecmd/adopt_test.go`

</details>

<details><summary>errcheck: Error return value of 'st.Close' is not checked (internal/servecmd/budget_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/budget_test.go`
Lines: 35, 105, 122
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `st.Close` is not checked
```

Source, line 35 (untrusted):
```text
	t.Cleanup(func() { st.Close() })
```

Files: `internal/servecmd/budget_test.go`

</details>

<details><summary>errcheck: Error return value of 'fmt.Fprint' is not checked (internal/servecmd/cfgloader.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/cfgloader.go`
Lines: 94
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprint` is not checked
```

Source, line 94 (untrusted):
```text
			fmt.Fprint(c.stderr, local.HostRoleText(string(r.Kind), r.Name))
```

Files: `internal/servecmd/cfgloader.go`

</details>

<details><summary>errcheck: Error return value of 'os.RemoveAll' is not checked (internal/servecmd/clone.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/clone.go`
Lines: 80
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.RemoveAll` is not checked
```

Source, line 80 (untrusted):
```text
			os.RemoveAll(tmp)
```

Files: `internal/servecmd/clone.go`

</details>

<details><summary>errcheck: Error return value of 'os.WriteFile' is not checked (internal/servecmd/clone_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/clone_test.go`
Lines: 127
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.WriteFile` is not checked
```

Source, line 127 (untrusted):
```text
			os.WriteFile(filepath.Join(p+".tmp-init", "junk"), []byte("x"), 0o600)
```

Files: `internal/servecmd/clone_test.go`

</details>

<details><summary>errcheck: Error return value is not checked (internal/servecmd/connect_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/connect_test.go`
Lines: 78, 165
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value is not checked
```

Source, line 78 (untrusted):
```text
		defer d.Close()
```

Files: `internal/servecmd/connect_test.go`

</details>

<details><summary>errcheck: Error return value of 'c.BudgetDown' is not checked (internal/servecmd/controls_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/controls_test.go`
Lines: 158
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `c.BudgetDown` is not checked
```

Source, line 158 (untrusted):
```text
	c.BudgetDown()
```

Files: `internal/servecmd/controls_test.go`

</details>

<details><summary>errcheck: Error return value of 'c.BudgetUp' is not checked (internal/servecmd/controls_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/controls_test.go`
Lines: 149, 150, 154
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `c.BudgetUp` is not checked
```

Source, line 149 (untrusted):
```text
	c.BudgetUp()
```

Files: `internal/servecmd/controls_test.go`

</details>

<details><summary>errcheck: Error return value of 'st.Close' is not checked (internal/servecmd/hostcpu_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/hostcpu_test.go`
Lines: 39
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `st.Close` is not checked
```

Source, line 39 (untrusted):
```text
	t.Cleanup(func() { st.Close() })
```

Files: `internal/servecmd/hostcpu_test.go`

</details>

<details><summary>errcheck: Error return value of 'again.Release' is not checked (internal/servecmd/isolation_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/isolation_test.go`
Lines: 163
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `again.Release` is not checked
```

Source, line 163 (untrusted):
```text
	again.Release()
```

Files: `internal/servecmd/isolation_test.go`

</details>

<details><summary>errcheck: Error return value of 'cd.Release' is not checked (internal/servecmd/isolation_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/isolation_test.go`
Lines: 150
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `cd.Release` is not checked
```

Source, line 150 (untrusted):
```text
	defer cd.Release()
```

Files: `internal/servecmd/isolation_test.go`

</details>

<details><summary>errcheck: Error return value of 's.Close' is not checked (internal/servecmd/jobinfo_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/jobinfo_test.go`
Lines: 29
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `s.Close` is not checked
```

Source, line 29 (untrusted):
```text
	t.Cleanup(func() { s.Close() })
```

Files: `internal/servecmd/jobinfo_test.go`

</details>

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/servecmd/limits_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/limits_test.go`
Lines: 101
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 101 (untrusted):
```text
			defer f.Close()
```

Files: `internal/servecmd/limits_test.go`

</details>

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/servecmd/reaping.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/reaping.go`
Lines: 324
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 324 (untrusted):
```text
		defer f.Close()
```

Files: `internal/servecmd/reaping.go`

</details>

<details><summary>errcheck: Error return value of 'st.Close' is not checked (internal/servecmd/reaping_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/reaping_test.go`
Lines: 45
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `st.Close` is not checked
```

Source, line 45 (untrusted):
```text
	t.Cleanup(func() { st.Close() })
```

Files: `internal/servecmd/reaping_test.go`

</details>

<details><summary>errcheck: Error return value is not checked (internal/servecmd/rebuild.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/rebuild.go`
Lines: 102
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value is not checked
```

Source, line 102 (untrusted):
```text
		defer closeFn()
```

Files: `internal/servecmd/rebuild.go`

</details>

<details><summary>errcheck: Error return value of 'db.Close' is not checked (internal/servecmd/rebuild.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/rebuild.go`
Lines: 118
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `db.Close` is not checked
```

Source, line 118 (untrusted):
```text
		defer db.Close()
```

Files: `internal/servecmd/rebuild.go`

</details>

<details><summary>errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/servecmd/rebuild.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/rebuild.go`
Lines: 139, 149, 153
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprintf` is not checked
```

Source, line 139 (untrusted):
```text
	fmt.Fprintf(e.Stdout, "replaced state of scanner %s: %d findings, %d suppressions\n", name, len(rows), len(sups))
```

Files: `internal/servecmd/rebuild.go`

</details>

<details><summary>errcheck: Error return value of 'fmt.Fprintln' is not checked (internal/servecmd/rebuild.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/rebuild.go`
Lines: 155, 158, 161
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprintln` is not checked
```

Source, line 155 (untrusted):
```text
		fmt.Fprintln(e.Stdout, "  + "+l)
```

Files: `internal/servecmd/rebuild.go`

</details>

<details><summary>errcheck: Error return value of 'leader.Release' is not checked (internal/servecmd/rebuild.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/rebuild.go`
Lines: 79
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `leader.Release` is not checked
```

Source, line 79 (untrusted):
```text
	defer leader.Release()
```

Files: `internal/servecmd/rebuild.go`

</details>

