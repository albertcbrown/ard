---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/controller

Issue #818, filed by the `lint` scanner from `d23f6503affef5c16a667e6ce6c8343c5fff1807`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/controller/lock_unix.go) <!-- ard:fp=lint:errcheck:internal/controller/lock_unix.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/controller/lock_unix.go) <!-- ard:fp=lint:errcheck:internal/controller/lock_unix.go:Error%20return%20value%20of%20%60fmt.Fprintf%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'cmd.Process.Kill' is not checked (internal/controller/lock_unix_test.go) <!-- ard:fp=lint:errcheck:internal/controller/lock_unix_test.go:Error%20return%20value%20of%20%60cmd.Process.Kill%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'cmd.Wait' is not checked (internal/controller/lock_unix_test.go) <!-- ard:fp=lint:errcheck:internal/controller/lock_unix_test.go:Error%20return%20value%20of%20%60cmd.Wait%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'l.Release' is not checked (internal/controller/lock_unix_test.go) <!-- ard:fp=lint:errcheck:internal/controller/lock_unix_test.go:Error%20return%20value%20of%20%60l.Release%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'l2.Release' is not checked (internal/controller/lock_unix_test.go) <!-- ard:fp=lint:errcheck:internal/controller/lock_unix_test.go:Error%20return%20value%20of%20%60l2.Release%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.Stdout.WriteString' is not checked (internal/controller/lock_unix_test.go) <!-- ard:fp=lint:errcheck:internal/controller/lock_unix_test.go:Error%20return%20value%20of%20%60os.Stdout.WriteString%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'st.Close' is not checked (internal/controller/status_test.go) <!-- ard:fp=lint:errcheck:internal/controller/status_test.go:Error%20return%20value%20of%20%60st.Close%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/controller/lock_unix.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/controller/lock_unix.go`
Lines: 50
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 50 (untrusted):
```text
		defer f.Close()
```

Files: `internal/controller/lock_unix.go`

</details>

<details><summary>errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/controller/lock_unix.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/controller/lock_unix.go`
Lines: 58
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprintf` is not checked
```

Source, line 58 (untrusted):
```text
		fmt.Fprintf(f, "pid=%d host=%s started=%s\n", os.Getpid(), host, time.Now().UTC().Format(time.RFC3339))
```

Files: `internal/controller/lock_unix.go`

</details>

<details><summary>errcheck: Error return value of 'cmd.Process.Kill' is not checked (internal/controller/lock_unix_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/controller/lock_unix_test.go`
Lines: 125
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `cmd.Process.Kill` is not checked
```

Source, line 125 (untrusted):
```text
	cmd.Process.Kill()
```

Files: `internal/controller/lock_unix_test.go`

</details>

<details><summary>errcheck: Error return value of 'cmd.Wait' is not checked (internal/controller/lock_unix_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/controller/lock_unix_test.go`
Lines: 126
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `cmd.Wait` is not checked
```

Source, line 126 (untrusted):
```text
	cmd.Wait()
```

Files: `internal/controller/lock_unix_test.go`

</details>

<details><summary>errcheck: Error return value of 'l.Release' is not checked (internal/controller/lock_unix_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/controller/lock_unix_test.go`
Lines: 61, 103, 131
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `l.Release` is not checked
```

Source, line 61 (untrusted):
```text
	defer l.Release()
```

Files: `internal/controller/lock_unix_test.go`

</details>

<details><summary>errcheck: Error return value of 'l2.Release' is not checked (internal/controller/lock_unix_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/controller/lock_unix_test.go`
Lines: 86
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `l2.Release` is not checked
```

Source, line 86 (untrusted):
```text
	l2.Release()
```

Files: `internal/controller/lock_unix_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.Stdout.WriteString' is not checked (internal/controller/lock_unix_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/controller/lock_unix_test.go`
Lines: 24, 28
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.Stdout.WriteString` is not checked
```

Source, line 24 (untrusted):
```text
			os.Stdout.WriteString("err " + err.Error() + "\n")
```

Files: `internal/controller/lock_unix_test.go`

</details>

<details><summary>errcheck: Error return value of 'st.Close' is not checked (internal/controller/status_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/controller/status_test.go`
Lines: 331
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `st.Close` is not checked
```

Source, line 331 (untrusted):
```text
			defer st.Close()
```

Files: `internal/controller/status_test.go`

</details>

