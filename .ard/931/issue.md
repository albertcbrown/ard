---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/executor/local

Issue #931, filed by the `lint` scanner from `821745b4a32ffc0900f90340f5ccbb45708ccf40`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'os.Chmod' is not checked (internal/executor/local/misc_test.go) <!-- ard:fp=lint:errcheck:internal/executor/local/misc_test.go:Error%20return%20value%20of%20%60os.Chmod%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'logf.Close' is not checked (internal/executor/local/proc_unix.go) <!-- ard:fp=lint:errcheck:internal/executor/local/proc_unix.go:Error%20return%20value%20of%20%60logf.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'outf.Close' is not checked (internal/executor/local/proc_unix.go) <!-- ard:fp=lint:errcheck:internal/executor/local/proc_unix.go:Error%20return%20value%20of%20%60outf.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'syscall.Kill' is not checked (internal/executor/local/proc_unix.go) <!-- ard:fp=lint:errcheck:internal/executor/local/proc_unix.go:Error%20return%20value%20of%20%60syscall.Kill%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'filepath.WalkDir' is not checked (internal/executor/local/sidecar_test.go) <!-- ard:fp=lint:errcheck:internal/executor/local/sidecar_test.go:Error%20return%20value%20of%20%60filepath.WalkDir%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'json.Unmarshal' is not checked (internal/executor/local/sidecar_test.go) <!-- ard:fp=lint:errcheck:internal/executor/local/sidecar_test.go:Error%20return%20value%20of%20%60json.Unmarshal%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.MkdirAll' is not checked (internal/executor/local/sidecar_test.go) <!-- ard:fp=lint:errcheck:internal/executor/local/sidecar_test.go:Error%20return%20value%20of%20%60os.MkdirAll%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'os.Chmod' is not checked (internal/executor/local/misc_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/local/misc_test.go`
Lines: 61
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.Chmod` is not checked
```

Source, line 61 (untrusted):
```text
	os.Chmod(filepath.Join(dir, "prompt.txt"), 0o755)
```

Files: `internal/executor/local/misc_test.go`

</details>

<details><summary>errcheck: Error return value of 'logf.Close' is not checked (internal/executor/local/proc_unix.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/local/proc_unix.go`
Lines: 123, 131, 168
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `logf.Close` is not checked
```

Source, line 123 (untrusted):
```text
		logf.Close()
```

Files: `internal/executor/local/proc_unix.go`

</details>

<details><summary>errcheck: Error return value of 'outf.Close' is not checked (internal/executor/local/proc_unix.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/local/proc_unix.go`
Lines: 132, 169
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `outf.Close` is not checked
```

Source, line 132 (untrusted):
```text
		outf.Close()
```

Files: `internal/executor/local/proc_unix.go`

</details>

<details><summary>errcheck: Error return value of 'syscall.Kill' is not checked (internal/executor/local/proc_unix.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/local/proc_unix.go`
Lines: 167, 200, 225
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `syscall.Kill` is not checked
```

Source, line 167 (untrusted):
```text
		syscall.Kill(-hh.PID, syscall.SIGKILL)
```

Files: `internal/executor/local/proc_unix.go`

</details>

<details><summary>errcheck: Error return value of 'filepath.WalkDir' is not checked (internal/executor/local/sidecar_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/local/sidecar_test.go`
Lines: 180, 293
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `filepath.WalkDir` is not checked
```

Source, line 180 (untrusted):
```text
	filepath.WalkDir(h.SidecarDir, func(p string, d fs.DirEntry, err error) error {
```

Files: `internal/executor/local/sidecar_test.go`

</details>

<details><summary>errcheck: Error return value of 'json.Unmarshal' is not checked (internal/executor/local/sidecar_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/local/sidecar_test.go`
Lines: 386
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `json.Unmarshal` is not checked
```

Source, line 386 (untrusted):
```text
	json.Unmarshal(b, &m)
```

Files: `internal/executor/local/sidecar_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.MkdirAll' is not checked (internal/executor/local/sidecar_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/local/sidecar_test.go`
Lines: 64
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.MkdirAll` is not checked
```

Source, line 64 (untrusted):
```text
		os.MkdirAll(filepath.Dir(p), 0o755)
```

Files: `internal/executor/local/sidecar_test.go`

</details>

