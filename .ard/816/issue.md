---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/configcmd

Issue #816, filed by the `lint` scanner from `d23f6503affef5c16a667e6ce6c8343c5fff1807`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'fmt.Fprint' is not checked (internal/configcmd/config.go) <!-- ard:fp=lint:errcheck:internal/configcmd/config.go:Error%20return%20value%20of%20%60fmt.Fprint%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/configcmd/config.go) <!-- ard:fp=lint:errcheck:internal/configcmd/config.go:Error%20return%20value%20of%20%60fmt.Fprintf%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'fmt.Fprintln' is not checked (internal/configcmd/config.go) <!-- ard:fp=lint:errcheck:internal/configcmd/config.go:Error%20return%20value%20of%20%60fmt.Fprintln%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.RemoveAll' is not checked (internal/configcmd/config.go) <!-- ard:fp=lint:errcheck:internal/configcmd/config.go:Error%20return%20value%20of%20%60os.RemoveAll%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'fmt.Fprint' is not checked (internal/configcmd/config.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/configcmd/config.go`
Lines: 65, 69
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprint` is not checked
```

Source, line 65 (untrusted):
```text
			fmt.Fprint(e.Stderr, local.HostRoleText(string(r.Kind), r.Name))
```

Files: `internal/configcmd/config.go`

</details>

<details><summary>errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/configcmd/config.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/configcmd/config.go`
Lines: 79
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprintf` is not checked
```

Source, line 79 (untrusted):
```text
			fmt.Fprintf(e.Stderr, "ard config check: rendering resolved config: %v\n", yamlErr)
```

Files: `internal/configcmd/config.go`

</details>

<details><summary>errcheck: Error return value of 'fmt.Fprintln' is not checked (internal/configcmd/config.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/configcmd/config.go`
Lines: 48, 73, 76
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprintln` is not checked
```

Source, line 48 (untrusted):
```text
	fmt.Fprintln(e.Stderr, "ard config check: github auth: "+authSummary())
```

Files: `internal/configcmd/config.go`

</details>

<details><summary>errcheck: Error return value of 'os.RemoveAll' is not checked (internal/configcmd/config.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/configcmd/config.go`
Lines: 120
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.RemoveAll` is not checked
```

Source, line 120 (untrusted):
```text
	defer os.RemoveAll(tmp)
```

Files: `internal/configcmd/config.go`

</details>

