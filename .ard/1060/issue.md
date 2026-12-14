---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/servecmd

Issue #1060, filed by the `lint` scanner from `78ad75ec0a8f3a0bf908b8dc7446c163e79759b3`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'db.Close' is not checked (internal/servecmd/rebuild_test.go) <!-- ard:fp=lint:errcheck:internal/servecmd/rebuild_test.go:Error%20return%20value%20of%20%60db.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'leader.Release' is not checked (internal/servecmd/rebuild_test.go) <!-- ard:fp=lint:errcheck:internal/servecmd/rebuild_test.go:Error%20return%20value%20of%20%60leader.Release%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'w.Scanners.Close' is not checked (internal/servecmd/rebuild_test.go) <!-- ard:fp=lint:errcheck:internal/servecmd/rebuild_test.go:Error%20return%20value%20of%20%60w.Scanners.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/servecmd/scannerinfo.go) <!-- ard:fp=lint:errcheck:internal/servecmd/scannerinfo.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value is not checked (internal/servecmd/serve.go) <!-- ard:fp=lint:errcheck:internal/servecmd/serve.go:Error%20return%20value%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'fmt.Fprintln' is not checked (internal/servecmd/serve.go) <!-- ard:fp=lint:errcheck:internal/servecmd/serve.go:Error%20return%20value%20of%20%60fmt.Fprintln%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'leader.Release' is not checked (internal/servecmd/serve.go) <!-- ard:fp=lint:errcheck:internal/servecmd/serve.go:Error%20return%20value%20of%20%60leader.Release%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'lf.Close' is not checked (internal/servecmd/serve.go) <!-- ard:fp=lint:errcheck:internal/servecmd/serve.go:Error%20return%20value%20of%20%60lf.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'scanners.Close' is not checked (internal/servecmd/serve.go) <!-- ard:fp=lint:errcheck:internal/servecmd/serve.go:Error%20return%20value%20of%20%60scanners.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'store.Close' is not checked (internal/servecmd/serve.go) <!-- ard:fp=lint:errcheck:internal/servecmd/serve.go:Error%20return%20value%20of%20%60store.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'l.Release' is not checked (internal/servecmd/serve_test.go) <!-- ard:fp=lint:errcheck:internal/servecmd/serve_test.go:Error%20return%20value%20of%20%60l.Release%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'st.Close' is not checked (internal/servecmd/serve_test.go) <!-- ard:fp=lint:errcheck:internal/servecmd/serve_test.go:Error%20return%20value%20of%20%60st.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'c.f.Close' is not checked (internal/servecmd/uilog.go) <!-- ard:fp=lint:errcheck:internal/servecmd/uilog.go:Error%20return%20value%20of%20%60c.f.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/servecmd/uilog.go) <!-- ard:fp=lint:errcheck:internal/servecmd/uilog.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'pw.Close' is not checked (internal/servecmd/uilog.go) <!-- ard:fp=lint:errcheck:internal/servecmd/uilog.go:Error%20return%20value%20of%20%60pw.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'r.Close' is not checked (internal/servecmd/uilog.go) <!-- ard:fp=lint:errcheck:internal/servecmd/uilog.go:Error%20return%20value%20of%20%60r.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'lf.Close' is not checked (internal/servecmd/uilog_test.go) <!-- ard:fp=lint:errcheck:internal/servecmd/uilog_test.go:Error%20return%20value%20of%20%60lf.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'pr.Close' is not checked (internal/servecmd/uilog_test.go) <!-- ard:fp=lint:errcheck:internal/servecmd/uilog_test.go:Error%20return%20value%20of%20%60pr.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'pw.Close' is not checked (internal/servecmd/uilog_test.go) <!-- ard:fp=lint:errcheck:internal/servecmd/uilog_test.go:Error%20return%20value%20of%20%60pw.Close%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'db.Close' is not checked (internal/servecmd/rebuild_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/rebuild_test.go`
Lines: 88
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `db.Close` is not checked
```

Source, line 88 (untrusted):
```text
	t.Cleanup(func() { db.Close() })
```

Files: `internal/servecmd/rebuild_test.go`

</details>

<details><summary>errcheck: Error return value of 'leader.Release' is not checked (internal/servecmd/rebuild_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/rebuild_test.go`
Lines: 164
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `leader.Release` is not checked
```

Source, line 164 (untrusted):
```text
	defer leader.Release()
```

Files: `internal/servecmd/rebuild_test.go`

</details>

<details><summary>errcheck: Error return value of 'w.Scanners.Close' is not checked (internal/servecmd/rebuild_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/rebuild_test.go`
Lines: 194
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `w.Scanners.Close` is not checked
```

Source, line 194 (untrusted):
```text
	defer w.Scanners.Close()
```

Files: `internal/servecmd/rebuild_test.go`

</details>

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/servecmd/scannerinfo.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/scannerinfo.go`
Lines: 251
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 251 (untrusted):
```text
	defer f.Close()
```

Files: `internal/servecmd/scannerinfo.go`

</details>

<details><summary>errcheck: Error return value is not checked (internal/servecmd/serve.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/serve.go`
Lines: 260
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value is not checked
```

Source, line 260 (untrusted):
```text
		defer d.Close()
```

Files: `internal/servecmd/serve.go`

</details>

<details><summary>errcheck: Error return value of 'fmt.Fprintln' is not checked (internal/servecmd/serve.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/serve.go`
Lines: 217
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprintln` is not checked
```

Source, line 217 (untrusted):
```text
		defer func() { fmt.Fprintln(e.Stderr, "logs:", path) }()
```

Files: `internal/servecmd/serve.go`

</details>

<details><summary>errcheck: Error return value of 'leader.Release' is not checked (internal/servecmd/serve.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/serve.go`
Lines: 183
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `leader.Release` is not checked
```

Source, line 183 (untrusted):
```text
	defer leader.Release()
```

Files: `internal/servecmd/serve.go`

</details>

<details><summary>errcheck: Error return value of 'lf.Close' is not checked (internal/servecmd/serve.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/serve.go`
Lines: 211
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `lf.Close` is not checked
```

Source, line 211 (untrusted):
```text
		defer lf.Close()
```

Files: `internal/servecmd/serve.go`

</details>

<details><summary>errcheck: Error return value of 'scanners.Close' is not checked (internal/servecmd/serve.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/serve.go`
Lines: 249
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `scanners.Close` is not checked
```

Source, line 249 (untrusted):
```text
	defer scanners.Close()
```

Files: `internal/servecmd/serve.go`

</details>

<details><summary>errcheck: Error return value of 'store.Close' is not checked (internal/servecmd/serve.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/serve.go`
Lines: 247
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `store.Close` is not checked
```

Source, line 247 (untrusted):
```text
	defer store.Close()
```

Files: `internal/servecmd/serve.go`

</details>

<details><summary>errcheck: Error return value of 'l.Release' is not checked (internal/servecmd/serve_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/serve_test.go`
Lines: 851
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `l.Release` is not checked
```

Source, line 851 (untrusted):
```text
	l.Release()
```

Files: `internal/servecmd/serve_test.go`

</details>

<details><summary>errcheck: Error return value of 'st.Close' is not checked (internal/servecmd/serve_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/serve_test.go`
Lines: 228, 282, 661
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `st.Close` is not checked
```

Source, line 228 (untrusted):
```text
	defer st.Close()
```

Files: `internal/servecmd/serve_test.go`

</details>

<details><summary>errcheck: Error return value of 'c.f.Close' is not checked (internal/servecmd/uilog.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/uilog.go`
Lines: 69
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `c.f.Close` is not checked
```

Source, line 69 (untrusted):
```text
		c.f.Close()
```

Files: `internal/servecmd/uilog.go`

</details>

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/servecmd/uilog.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/uilog.go`
Lines: 49, 54
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 49 (untrusted):
```text
		f.Close()
```

Files: `internal/servecmd/uilog.go`

</details>

<details><summary>errcheck: Error return value of 'pw.Close' is not checked (internal/servecmd/uilog.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/uilog.go`
Lines: 116
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `pw.Close` is not checked
```

Source, line 116 (untrusted):
```text
			pw.Close()
```

Files: `internal/servecmd/uilog.go`

</details>

<details><summary>errcheck: Error return value of 'r.Close' is not checked (internal/servecmd/uilog.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/uilog.go`
Lines: 110
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `r.Close` is not checked
```

Source, line 110 (untrusted):
```text
		r.Close()
```

Files: `internal/servecmd/uilog.go`

</details>

<details><summary>errcheck: Error return value of 'lf.Close' is not checked (internal/servecmd/uilog_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/uilog_test.go`
Lines: 54
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `lf.Close` is not checked
```

Source, line 54 (untrusted):
```text
	defer lf.Close()
```

Files: `internal/servecmd/uilog_test.go`

</details>

<details><summary>errcheck: Error return value of 'pr.Close' is not checked (internal/servecmd/uilog_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/uilog_test.go`
Lines: 24
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `pr.Close` is not checked
```

Source, line 24 (untrusted):
```text
	defer pr.Close()
```

Files: `internal/servecmd/uilog_test.go`

</details>

<details><summary>errcheck: Error return value of 'pw.Close' is not checked (internal/servecmd/uilog_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/servecmd/uilog_test.go`
Lines: 25
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `pw.Close` is not checked
```

Source, line 25 (untrusted):
```text
	defer pw.Close()
```

Files: `internal/servecmd/uilog_test.go`

</details>

