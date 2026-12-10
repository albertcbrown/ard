---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/cli

Issue #676, filed by the `lint` scanner from `bf8be7de0df3d432fb1a225bf32c33aa62ac7b2b`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'fmt.Fprint' is not checked (internal/cli/cli_test.go) <!-- ard:fp=lint:errcheck:internal/cli/cli_test.go:Error%20return%20value%20of%20%60fmt.Fprint%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/cli/cmd_version.go) <!-- ard:fp=lint:errcheck:internal/cli/cmd_version.go:Error%20return%20value%20of%20%60fmt.Fprintf%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/cli/run.go) <!-- ard:fp=lint:errcheck:internal/cli/run.go:Error%20return%20value%20of%20%60fmt.Fprintf%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'fmt.Fprint' is not checked (internal/cli/cli_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/cli/cli_test.go`
Lines: 275
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprint` is not checked
```

Source, line 275 (untrusted):
```text
				fmt.Fprint(e.Stdout, "hello stdout")
```

Files: `internal/cli/cli_test.go`

</details>

<details><summary>errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/cli/cmd_version.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/cli/cmd_version.go`
Lines: 15
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprintf` is not checked
```

Source, line 15 (untrusted):
```text
			fmt.Fprintf(cmd.OutOrStdout(), "ard %s\n", app.Version)
```

Files: `internal/cli/cmd_version.go`

</details>

<details><summary>errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/cli/run.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/cli/run.go`
Lines: 33, 36
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprintf` is not checked
```

Source, line 33 (untrusted):
```text
		fmt.Fprintf(stderr, "%v\n", ee.Err)
```

Files: `internal/cli/run.go`

</details>

