---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/redact

Issue #1044, filed by the `lint` scanner from `b589d6a0a3f6d80dd6b54cd988633033d3537fcd`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/redact/gitleaks.go) <!-- ard:fp=lint:errcheck:internal/redact/gitleaks.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.RemoveAll' is not checked (internal/redact/gitleaks.go) <!-- ard:fp=lint:errcheck:internal/redact/gitleaks.go:Error%20return%20value%20of%20%60os.RemoveAll%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.WriteFile' is not checked (internal/redact/pii_test.go) <!-- ard:fp=lint:errcheck:internal/redact/pii_test.go:Error%20return%20value%20of%20%60os.WriteFile%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'sec.Add' is not checked (internal/redact/pii_test.go) <!-- ard:fp=lint:errcheck:internal/redact/pii_test.go:Error%20return%20value%20of%20%60sec.Add%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'cur.Close' is not checked (internal/redact/redact.go) <!-- ard:fp=lint:errcheck:internal/redact/redact.go:Error%20return%20value%20of%20%60cur.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/redact/redact.go) <!-- ard:fp=lint:errcheck:internal/redact/redact.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'in.Close' is not checked (internal/redact/redact.go) <!-- ard:fp=lint:errcheck:internal/redact/redact.go:Error%20return%20value%20of%20%60in.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'next.Close' is not checked (internal/redact/redact.go) <!-- ard:fp=lint:errcheck:internal/redact/redact.go:Error%20return%20value%20of%20%60next.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.Remove' is not checked (internal/redact/redact.go) <!-- ard:fp=lint:errcheck:internal/redact/redact.go:Error%20return%20value%20of%20%60os.Remove%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'tmp.Close' is not checked (internal/redact/redact.go) <!-- ard:fp=lint:errcheck:internal/redact/redact.go:Error%20return%20value%20of%20%60tmp.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/redact/redact_test.go) <!-- ard:fp=lint:errcheck:internal/redact/redact_test.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.Chmod' is not checked (internal/redact/redact_test.go) <!-- ard:fp=lint:errcheck:internal/redact/redact_test.go:Error%20return%20value%20of%20%60os.Chmod%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/redact/gitleaks.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/redact/gitleaks.go`
Lines: 74
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 74 (untrusted):
```text
		f.Close()
```

Files: `internal/redact/gitleaks.go`

</details>

<details><summary>errcheck: Error return value of 'os.RemoveAll' is not checked (internal/redact/gitleaks.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/redact/gitleaks.go`
Lines: 63
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.RemoveAll` is not checked
```

Source, line 63 (untrusted):
```text
	defer os.RemoveAll(dir)
```

Files: `internal/redact/gitleaks.go`

</details>

<details><summary>errcheck: Error return value of 'os.WriteFile' is not checked (internal/redact/pii_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/redact/pii_test.go`
Lines: 107, 144
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.WriteFile` is not checked
```

Source, line 107 (untrusted):
```text
		os.WriteFile(src, []byte(in), 0o600)
```

Files: `internal/redact/pii_test.go`

</details>

<details><summary>errcheck: Error return value of 'sec.Add' is not checked (internal/redact/pii_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/redact/pii_test.go`
Lines: 99
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `sec.Add` is not checked
```

Source, line 99 (untrusted):
```text
	sec.Add("tok", tok)
```

Files: `internal/redact/pii_test.go`

</details>

<details><summary>errcheck: Error return value of 'cur.Close' is not checked (internal/redact/redact.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/redact/redact.go`
Lines: 265
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `cur.Close` is not checked
```

Source, line 265 (untrusted):
```text
	cur.Close()
```

Files: `internal/redact/redact.go`

</details>

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/redact/redact.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/redact/redact.go`
Lines: 160
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 160 (untrusted):
```text
		f.Close()
```

Files: `internal/redact/redact.go`

</details>

<details><summary>errcheck: Error return value of 'in.Close' is not checked (internal/redact/redact.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/redact/redact.go`
Lines: 93
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `in.Close` is not checked
```

Source, line 93 (untrusted):
```text
	defer in.Close()
```

Files: `internal/redact/redact.go`

</details>

<details><summary>errcheck: Error return value of 'next.Close' is not checked (internal/redact/redact.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/redact/redact.go`
Lines: 260
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `next.Close` is not checked
```

Source, line 260 (untrusted):
```text
		next.Close()
```

Files: `internal/redact/redact.go`

</details>

<details><summary>errcheck: Error return value of 'os.Remove' is not checked (internal/redact/redact.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/redact/redact.go`
Lines: 103, 149, 261, 266
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.Remove` is not checked
```

Source, line 103 (untrusted):
```text
			os.Remove(tmpName)
```

Files: `internal/redact/redact.go`

</details>

<details><summary>errcheck: Error return value of 'tmp.Close' is not checked (internal/redact/redact.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/redact/redact.go`
Lines: 102
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `tmp.Close` is not checked
```

Source, line 102 (untrusted):
```text
			tmp.Close()
```

Files: `internal/redact/redact.go`

</details>

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/redact/redact_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/redact/redact_test.go`
Lines: 256, 318
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 256 (untrusted):
```text
			f.Close()
```

Files: `internal/redact/redact_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.Chmod' is not checked (internal/redact/redact_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/redact/redact_test.go`
Lines: 254
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.Chmod` is not checked
```

Source, line 254 (untrusted):
```text
		defer os.Chmod(ro, 0o700)
```

Files: `internal/redact/redact_test.go`

</details>

