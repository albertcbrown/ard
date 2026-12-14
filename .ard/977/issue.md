---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/initcmd

Issue #977, filed by the `lint` scanner from `4b4bcfc7500c1c9d20cafdf3e9fe7403e155584e`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value is not checked (internal/initcmd/initcmd.go) <!-- ard:fp=lint:errcheck:internal/initcmd/initcmd.go:Error%20return%20value%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'c.Close' is not checked (internal/initcmd/initcmd.go) <!-- ard:fp=lint:errcheck:internal/initcmd/initcmd.go:Error%20return%20value%20of%20%60c.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/initcmd/initcmd.go) <!-- ard:fp=lint:errcheck:internal/initcmd/initcmd.go:Error%20return%20value%20of%20%60fmt.Fprintf%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'fmt.Fprintln' is not checked (internal/initcmd/initcmd.go) <!-- ard:fp=lint:errcheck:internal/initcmd/initcmd.go:Error%20return%20value%20of%20%60fmt.Fprintln%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.RemoveAll' is not checked (internal/initcmd/initcmd.go) <!-- ard:fp=lint:errcheck:internal/initcmd/initcmd.go:Error%20return%20value%20of%20%60os.RemoveAll%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/initcmd/local.go) <!-- ard:fp=lint:errcheck:internal/initcmd/local.go:Error%20return%20value%20of%20%60fmt.Fprintf%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'fmt.Fprintln' is not checked (internal/initcmd/local.go) <!-- ard:fp=lint:errcheck:internal/initcmd/local.go:Error%20return%20value%20of%20%60fmt.Fprintln%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.Remove' is not checked (internal/initcmd/local.go) <!-- ard:fp=lint:errcheck:internal/initcmd/local.go:Error%20return%20value%20of%20%60os.Remove%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'tmp.Close' is not checked (internal/initcmd/local.go) <!-- ard:fp=lint:errcheck:internal/initcmd/local.go:Error%20return%20value%20of%20%60tmp.Close%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value is not checked (internal/initcmd/initcmd.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/initcmd/initcmd.go`
Lines: 160
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value is not checked
```

Source, line 160 (untrusted):
```text
		defer d.Close()
```

Files: `internal/initcmd/initcmd.go`

</details>

<details><summary>errcheck: Error return value of 'c.Close' is not checked (internal/initcmd/initcmd.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/initcmd/initcmd.go`
Lines: 91
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `c.Close` is not checked
```

Source, line 91 (untrusted):
```text
			defer c.Close()
```

Files: `internal/initcmd/initcmd.go`

</details>

<details><summary>errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/initcmd/initcmd.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/initcmd/initcmd.go`
Lines: 222, 277, 279, 291, 295, 315
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprintf` is not checked
```

Source, line 222 (untrusted):
```text
			fmt.Fprintf(e.Stdout, "recording %d unchanged starter files in %s\n", len(nl.Files)-len(lock.Files), LockPath)
```

Files: `internal/initcmd/initcmd.go`

</details>

<details><summary>errcheck: Error return value of 'fmt.Fprintln' is not checked (internal/initcmd/initcmd.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/initcmd/initcmd.go`
Lines: 211, 260, 281
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprintln` is not checked
```

Source, line 211 (untrusted):
```text
			fmt.Fprintln(e.Stderr, "warning: "+w)
```

Files: `internal/initcmd/initcmd.go`

</details>

<details><summary>errcheck: Error return value of 'os.RemoveAll' is not checked (internal/initcmd/initcmd.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/initcmd/initcmd.go`
Lines: 176
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.RemoveAll` is not checked
```

Source, line 176 (untrusted):
```text
	defer os.RemoveAll(tmp)
```

Files: `internal/initcmd/initcmd.go`

</details>

<details><summary>errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/initcmd/local.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/initcmd/local.go`
Lines: 103, 105, 107, 118
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprintf` is not checked
```

Source, line 103 (untrusted):
```text
			fmt.Fprintf(e.Stdout, "warning: permissions not checked: %v\n", err)
```

Files: `internal/initcmd/local.go`

</details>

<details><summary>errcheck: Error return value of 'fmt.Fprintln' is not checked (internal/initcmd/local.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/initcmd/local.go`
Lines: 63, 113, 115, 116, 119
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprintln` is not checked
```

Source, line 63 (untrusted):
```text
			fmt.Fprintln(e.Stderr, "warning: "+w)
```

Files: `internal/initcmd/local.go`

</details>

<details><summary>errcheck: Error return value of 'os.Remove' is not checked (internal/initcmd/local.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/initcmd/local.go`
Lines: 192
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.Remove` is not checked
```

Source, line 192 (untrusted):
```text
	defer os.Remove(tmp.Name())
```

Files: `internal/initcmd/local.go`

</details>

<details><summary>errcheck: Error return value of 'tmp.Close' is not checked (internal/initcmd/local.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/initcmd/local.go`
Lines: 198, 202
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `tmp.Close` is not checked
```

Source, line 198 (untrusted):
```text
		tmp.Close()
```

Files: `internal/initcmd/local.go`

</details>

