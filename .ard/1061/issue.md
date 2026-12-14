---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/setupcmd

Issue #1061, filed by the `lint` scanner from `78ad75ec0a8f3a0bf908b8dc7446c163e79759b3`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/setupcmd/cmd.go) <!-- ard:fp=lint:errcheck:internal/setupcmd/cmd.go:Error%20return%20value%20of%20%60fmt.Fprintf%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/setupcmd/cmd_test.go) <!-- ard:fp=lint:errcheck:internal/setupcmd/cmd_test.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'r.Close' is not checked (internal/setupcmd/cmd_test.go) <!-- ard:fp=lint:errcheck:internal/setupcmd/cmd_test.go:Error%20return%20value%20of%20%60r.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'w.Close' is not checked (internal/setupcmd/cmd_test.go) <!-- ard:fp=lint:errcheck:internal/setupcmd/cmd_test.go:Error%20return%20value%20of%20%60w.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'resp.Body.Close' is not checked (internal/setupcmd/convert.go) <!-- ard:fp=lint:errcheck:internal/setupcmd/convert.go:Error%20return%20value%20of%20%60resp.Body.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/setupcmd/createapp.go) <!-- ard:fp=lint:errcheck:internal/setupcmd/createapp.go:Error%20return%20value%20of%20%60fmt.Fprintf%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'fmt.Fprintln' is not checked (internal/setupcmd/createapp.go) <!-- ard:fp=lint:errcheck:internal/setupcmd/createapp.go:Error%20return%20value%20of%20%60fmt.Fprintln%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'resp.Body.Close' is not checked (internal/setupcmd/createapp.go) <!-- ard:fp=lint:errcheck:internal/setupcmd/createapp.go:Error%20return%20value%20of%20%60resp.Body.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'page.Body.Close' is not checked (internal/setupcmd/createapp_test.go) <!-- ard:fp=lint:errcheck:internal/setupcmd/createapp_test.go:Error%20return%20value%20of%20%60page.Body.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'r.Body.Close' is not checked (internal/setupcmd/createapp_test.go) <!-- ard:fp=lint:errcheck:internal/setupcmd/createapp_test.go:Error%20return%20value%20of%20%60r.Body.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'resp.Body.Close' is not checked (internal/setupcmd/createapp_test.go) <!-- ard:fp=lint:errcheck:internal/setupcmd/createapp_test.go:Error%20return%20value%20of%20%60resp.Body.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/setupcmd/keyfile.go) <!-- ard:fp=lint:errcheck:internal/setupcmd/keyfile.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/setupcmd/report.go) <!-- ard:fp=lint:errcheck:internal/setupcmd/report.go:Error%20return%20value%20of%20%60fmt.Fprintf%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'fmt.Fprintln' is not checked (internal/setupcmd/report.go) <!-- ard:fp=lint:errcheck:internal/setupcmd/report.go:Error%20return%20value%20of%20%60fmt.Fprintln%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/setupcmd/setup.go) <!-- ard:fp=lint:errcheck:internal/setupcmd/setup.go:Error%20return%20value%20of%20%60fmt.Fprintf%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/setupcmd/cmd.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/setupcmd/cmd.go`
Lines: 167
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprintf` is not checked
```

Source, line 167 (untrusted):
```text
	fmt.Fprintf(out, "%s [y/N] ", prompt)
```

Files: `internal/setupcmd/cmd.go`

</details>

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/setupcmd/cmd_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/setupcmd/cmd_test.go`
Lines: 199, 209
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 199 (untrusted):
```text
		f.Close()
```

Files: `internal/setupcmd/cmd_test.go`

</details>

<details><summary>errcheck: Error return value of 'r.Close' is not checked (internal/setupcmd/cmd_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/setupcmd/cmd_test.go`
Lines: 186
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `r.Close` is not checked
```

Source, line 186 (untrusted):
```text
		defer r.Close()
```

Files: `internal/setupcmd/cmd_test.go`

</details>

<details><summary>errcheck: Error return value of 'w.Close' is not checked (internal/setupcmd/cmd_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/setupcmd/cmd_test.go`
Lines: 187
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `w.Close` is not checked
```

Source, line 187 (untrusted):
```text
		defer w.Close()
```

Files: `internal/setupcmd/cmd_test.go`

</details>

<details><summary>errcheck: Error return value of 'resp.Body.Close' is not checked (internal/setupcmd/convert.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/setupcmd/convert.go`
Lines: 54
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `resp.Body.Close` is not checked
```

Source, line 54 (untrusted):
```text
	defer resp.Body.Close()
```

Files: `internal/setupcmd/convert.go`

</details>

<details><summary>errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/setupcmd/createapp.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/setupcmd/createapp.go`
Lines: 105, 121, 145, 148, 150, 154, 164
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprintf` is not checked
```

Source, line 105 (untrusted):
```text
		fmt.Fprintf(e.Stdout, "dry-run: would create a GitHub App; nothing was created.\nmanifest URL: %s\nmanifest:\n%s\n", ManifestURL(repo.Owner, isOrg, "<state>"), b)
```

Files: `internal/setupcmd/createapp.go`

</details>

<details><summary>errcheck: Error return value of 'fmt.Fprintln' is not checked (internal/setupcmd/createapp.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/setupcmd/createapp.go`
Lines: 123, 162
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprintln` is not checked
```

Source, line 123 (untrusted):
```text
			fmt.Fprintln(e.Stdout, "could not open a browser; open the URL above yourself")
```

Files: `internal/setupcmd/createapp.go`

</details>

<details><summary>errcheck: Error return value of 'resp.Body.Close' is not checked (internal/setupcmd/createapp.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/setupcmd/createapp.go`
Lines: 200
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `resp.Body.Close` is not checked
```

Source, line 200 (untrusted):
```text
	defer resp.Body.Close()
```

Files: `internal/setupcmd/createapp.go`

</details>

<details><summary>errcheck: Error return value of 'page.Body.Close' is not checked (internal/setupcmd/createapp_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/setupcmd/createapp_test.go`
Lines: 108
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `page.Body.Close` is not checked
```

Source, line 108 (untrusted):
```text
	page.Body.Close()
```

Files: `internal/setupcmd/createapp_test.go`

</details>

<details><summary>errcheck: Error return value of 'r.Body.Close' is not checked (internal/setupcmd/createapp_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/setupcmd/createapp_test.go`
Lines: 116, 124, 133, 145, 285, 334
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `r.Body.Close` is not checked
```

Source, line 116 (untrusted):
```text
	r.Body.Close()
```

Files: `internal/setupcmd/createapp_test.go`

</details>

<details><summary>errcheck: Error return value of 'resp.Body.Close' is not checked (internal/setupcmd/createapp_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/setupcmd/createapp_test.go`
Lines: 278, 331
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `resp.Body.Close` is not checked
```

Source, line 278 (untrusted):
```text
					resp.Body.Close()
```

Files: `internal/setupcmd/createapp_test.go`

</details>

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/setupcmd/keyfile.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/setupcmd/keyfile.go`
Lines: 50, 54
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 50 (untrusted):
```text
		f.Close()
```

Files: `internal/setupcmd/keyfile.go`

</details>

<details><summary>errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/setupcmd/report.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/setupcmd/report.go`
Lines: 58, 62, 65
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprintf` is not checked
```

Source, line 58 (untrusted):
```text
			fmt.Fprintf(w, "manual: %s: %s\n", x.Name, x.Detail)
```

Files: `internal/setupcmd/report.go`

</details>

<details><summary>errcheck: Error return value of 'fmt.Fprintln' is not checked (internal/setupcmd/report.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/setupcmd/report.go`
Lines: 54
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprintln` is not checked
```

Source, line 54 (untrusted):
```text
		fmt.Fprintln(w, "dry-run: nothing is written")
```

Files: `internal/setupcmd/report.go`

</details>

<details><summary>errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/setupcmd/setup.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/setupcmd/setup.go`
Lines: 69
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprintf` is not checked
```

Source, line 69 (untrusted):
```text
			fmt.Fprintf(out, "warning: %s\n", w)
```

Files: `internal/setupcmd/setup.go`

</details>

