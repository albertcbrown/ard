---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/jobexec

Issue #978, filed by the `lint` scanner from `4b4bcfc7500c1c9d20cafdf3e9fe7403e155584e`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'devNull.Close' is not checked (internal/jobexec/exec.go) <!-- ard:fp=lint:errcheck:internal/jobexec/exec.go:Error%20return%20value%20of%20%60devNull.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/jobexec/exec.go) <!-- ard:fp=lint:errcheck:internal/jobexec/exec.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'filepath.WalkDir' is not checked (internal/jobexec/exec.go) <!-- ard:fp=lint:errcheck:internal/jobexec/exec.go:Error%20return%20value%20of%20%60filepath.WalkDir%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/jobexec/exec.go) <!-- ard:fp=lint:errcheck:internal/jobexec/exec.go:Error%20return%20value%20of%20%60fmt.Fprintf%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.Chmod' is not checked (internal/jobexec/exec.go) <!-- ard:fp=lint:errcheck:internal/jobexec/exec.go:Error%20return%20value%20of%20%60os.Chmod%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'outFile.Close' is not checked (internal/jobexec/exec.go) <!-- ard:fp=lint:errcheck:internal/jobexec/exec.go:Error%20return%20value%20of%20%60outFile.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'c.Start' is not checked (internal/jobexec/exec_test.go) <!-- ard:fp=lint:errcheck:internal/jobexec/exec_test.go:Error%20return%20value%20of%20%60c.Start%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'fmt.Fprintln' is not checked (internal/jobexec/exec_test.go) <!-- ard:fp=lint:errcheck:internal/jobexec/exec_test.go:Error%20return%20value%20of%20%60fmt.Fprintln%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.MkdirAll' is not checked (internal/jobexec/exec_test.go) <!-- ard:fp=lint:errcheck:internal/jobexec/exec_test.go:Error%20return%20value%20of%20%60os.MkdirAll%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.Mkdir' is not checked (internal/jobexec/exec_test.go) <!-- ard:fp=lint:errcheck:internal/jobexec/exec_test.go:Error%20return%20value%20of%20%60os.Mkdir%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.WriteFile' is not checked (internal/jobexec/exec_test.go) <!-- ard:fp=lint:errcheck:internal/jobexec/exec_test.go:Error%20return%20value%20of%20%60os.WriteFile%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'syscall.Kill' is not checked (internal/jobexec/exec_test.go) <!-- ard:fp=lint:errcheck:internal/jobexec/exec_test.go:Error%20return%20value%20of%20%60syscall.Kill%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'devNull.Close' is not checked (internal/jobexec/exec.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/jobexec/exec.go`
Lines: 66
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `devNull.Close` is not checked
```

Source, line 66 (untrusted):
```text
	defer devNull.Close()
```

Files: `internal/jobexec/exec.go`

</details>

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/jobexec/exec.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/jobexec/exec.go`
Lines: 163, 167
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 163 (untrusted):
```text
		f.Close()
```

Files: `internal/jobexec/exec.go`

</details>

<details><summary>errcheck: Error return value of 'filepath.WalkDir' is not checked (internal/jobexec/exec.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/jobexec/exec.go`
Lines: 177
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `filepath.WalkDir` is not checked
```

Source, line 177 (untrusted):
```text
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
```

Files: `internal/jobexec/exec.go`

</details>

<details><summary>errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/jobexec/exec.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/jobexec/exec.go`
Lines: 81
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprintf` is not checked
```

Source, line 81 (untrusted):
```text
		fmt.Fprintf(stderr, "job-exec: %v\n", err)
```

Files: `internal/jobexec/exec.go`

</details>

<details><summary>errcheck: Error return value of 'os.Chmod' is not checked (internal/jobexec/exec.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/jobexec/exec.go`
Lines: 187, 189
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.Chmod` is not checked
```

Source, line 187 (untrusted):
```text
			os.Chmod(p, st.Mode().Perm()|0o050)
```

Files: `internal/jobexec/exec.go`

</details>

<details><summary>errcheck: Error return value of 'outFile.Close' is not checked (internal/jobexec/exec.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/jobexec/exec.go`
Lines: 61
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `outFile.Close` is not checked
```

Source, line 61 (untrusted):
```text
	defer outFile.Close()
```

Files: `internal/jobexec/exec.go`

</details>

<details><summary>errcheck: Error return value of 'c.Start' is not checked (internal/jobexec/exec_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/jobexec/exec_test.go`
Lines: 47
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `c.Start` is not checked
```

Source, line 47 (untrusted):
```text
		c.Start()
```

Files: `internal/jobexec/exec_test.go`

</details>

<details><summary>errcheck: Error return value of 'fmt.Fprintln' is not checked (internal/jobexec/exec_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/jobexec/exec_test.go`
Lines: 36
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprintln` is not checked
```

Source, line 36 (untrusted):
```text
		fmt.Fprintln(os.Stdout, "to-stdout")
```

Files: `internal/jobexec/exec_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.MkdirAll' is not checked (internal/jobexec/exec_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/jobexec/exec_test.go`
Lines: 70
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.MkdirAll` is not checked
```

Source, line 70 (untrusted):
```text
		os.MkdirAll(d, 0o755)
```

Files: `internal/jobexec/exec_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.Mkdir' is not checked (internal/jobexec/exec_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/jobexec/exec_test.go`
Lines: 51
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.Mkdir` is not checked
```

Source, line 51 (untrusted):
```text
		os.Mkdir(filepath.Join(os.Getenv("ARD_WORK"), "d"), 0o700)
```

Files: `internal/jobexec/exec_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.WriteFile' is not checked (internal/jobexec/exec_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/jobexec/exec_test.go`
Lines: 48, 50, 52, 206
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.WriteFile` is not checked
```

Source, line 48 (untrusted):
```text
		os.WriteFile(os.Getenv("ARD_PIDFILE"), []byte(strconv.Itoa(c.Process.Pid)), 0o644)
```

Files: `internal/jobexec/exec_test.go`

</details>

<details><summary>errcheck: Error return value of 'syscall.Kill' is not checked (internal/jobexec/exec_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/jobexec/exec_test.go`
Lines: 199
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `syscall.Kill` is not checked
```

Source, line 199 (untrusted):
```text
		syscall.Kill(pid, syscall.SIGKILL)
```

Files: `internal/jobexec/exec_test.go`

</details>

