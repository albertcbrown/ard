---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/jobpre

Issue #1007, filed by the `lint` scanner from `2f9711c050a14933a3a044080a008fbf86a12bad`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/jobpre/pre.go) <!-- ard:fp=lint:errcheck:internal/jobpre/pre.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.Remove' is not checked (internal/jobpre/pre.go) <!-- ard:fp=lint:errcheck:internal/jobpre/pre.go:Error%20return%20value%20of%20%60os.Remove%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.Setenv' is not checked (internal/jobpre/pre.go) <!-- ard:fp=lint:errcheck:internal/jobpre/pre.go:Error%20return%20value%20of%20%60os.Setenv%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'src.Close' is not checked (internal/jobpre/pre.go) <!-- ard:fp=lint:errcheck:internal/jobpre/pre.go:Error%20return%20value%20of%20%60src.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'tmp.Close' is not checked (internal/jobpre/pre.go) <!-- ard:fp=lint:errcheck:internal/jobpre/pre.go:Error%20return%20value%20of%20%60tmp.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.MkdirAll' is not checked (internal/jobpre/pre_test.go) <!-- ard:fp=lint:errcheck:internal/jobpre/pre_test.go:Error%20return%20value%20of%20%60os.MkdirAll%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.Remove' is not checked (internal/jobpre/pre_test.go) <!-- ard:fp=lint:errcheck:internal/jobpre/pre_test.go:Error%20return%20value%20of%20%60os.Remove%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.Symlink' is not checked (internal/jobpre/pre_test.go) <!-- ard:fp=lint:errcheck:internal/jobpre/pre_test.go:Error%20return%20value%20of%20%60os.Symlink%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/jobpre/pre.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/jobpre/pre.go`
Lines: 82
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 82 (untrusted):
```text
	defer f.Close()
```

Files: `internal/jobpre/pre.go`

</details>

<details><summary>errcheck: Error return value of 'os.Remove' is not checked (internal/jobpre/pre.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/jobpre/pre.go`
Lines: 307
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.Remove` is not checked
```

Source, line 307 (untrusted):
```text
	defer os.Remove(tmp.Name())
```

Files: `internal/jobpre/pre.go`

</details>

<details><summary>errcheck: Error return value of 'os.Setenv' is not checked (internal/jobpre/pre.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/jobpre/pre.go`
Lines: 118
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.Setenv` is not checked
```

Source, line 118 (untrusted):
```text
		os.Setenv(k, v)
```

Files: `internal/jobpre/pre.go`

</details>

<details><summary>errcheck: Error return value of 'src.Close' is not checked (internal/jobpre/pre.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/jobpre/pre.go`
Lines: 302
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `src.Close` is not checked
```

Source, line 302 (untrusted):
```text
	defer src.Close()
```

Files: `internal/jobpre/pre.go`

</details>

<details><summary>errcheck: Error return value of 'tmp.Close' is not checked (internal/jobpre/pre.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/jobpre/pre.go`
Lines: 309, 313
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `tmp.Close` is not checked
```

Source, line 309 (untrusted):
```text
		tmp.Close()
```

Files: `internal/jobpre/pre.go`

</details>

<details><summary>errcheck: Error return value of 'os.MkdirAll' is not checked (internal/jobpre/pre_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/jobpre/pre_test.go`
Lines: 42, 65, 75, 93
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.MkdirAll` is not checked
```

Source, line 42 (untrusted):
```text
	os.MkdirAll(filepath.Dir(p), 0o755)
```

Files: `internal/jobpre/pre_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.Remove' is not checked (internal/jobpre/pre_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/jobpre/pre_test.go`
Lines: 239, 244
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.Remove` is not checked
```

Source, line 239 (untrusted):
```text
	os.Remove(filepath.Join(f.secret, jobpod.ItemManifest))
```

Files: `internal/jobpre/pre_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.Symlink' is not checked (internal/jobpre/pre_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/jobpre/pre_test.go`
Lines: 59, 60
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.Symlink` is not checked
```

Source, line 59 (untrusted):
```text
	os.Symlink("a.txt", filepath.Join(seed, "link"))
```

Files: `internal/jobpre/pre_test.go`

</details>

