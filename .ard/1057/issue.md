---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/roles

Issue #1057, filed by the `lint` scanner from `78ad75ec0a8f3a0bf908b8dc7446c163e79759b3`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'filepath.WalkDir' is not checked (internal/roles/cve_test.go) <!-- ard:fp=lint:errcheck:internal/roles/cve_test.go:Error%20return%20value%20of%20%60filepath.WalkDir%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.RemoveAll' is not checked (internal/roles/docs_test.go) <!-- ard:fp=lint:errcheck:internal/roles/docs_test.go:Error%20return%20value%20of%20%60os.RemoveAll%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.WriteFile' is not checked (internal/roles/errcodes_test.go) <!-- ard:fp=lint:errcheck:internal/roles/errcodes_test.go:Error%20return%20value%20of%20%60os.WriteFile%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.Remove' is not checked (internal/roles/lts_test.go) <!-- ard:fp=lint:errcheck:internal/roles/lts_test.go:Error%20return%20value%20of%20%60os.Remove%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'dec.Token' is not checked (internal/roles/roles_test.go) <!-- ard:fp=lint:errcheck:internal/roles/roles_test.go:Error%20return%20value%20of%20%60dec.Token%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.Mkdir' is not checked (internal/roles/trufflehog_history_test.go) <!-- ard:fp=lint:errcheck:internal/roles/trufflehog_history_test.go:Error%20return%20value%20of%20%60os.Mkdir%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.WriteFile' is not checked (internal/roles/trufflehog_history_test.go) <!-- ard:fp=lint:errcheck:internal/roles/trufflehog_history_test.go:Error%20return%20value%20of%20%60os.WriteFile%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.MkdirAll' is not checked (internal/roles/trufflehog_test.go) <!-- ard:fp=lint:errcheck:internal/roles/trufflehog_test.go:Error%20return%20value%20of%20%60os.MkdirAll%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.WriteFile' is not checked (internal/roles/trufflehog_test.go) <!-- ard:fp=lint:errcheck:internal/roles/trufflehog_test.go:Error%20return%20value%20of%20%60os.WriteFile%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'filepath.WalkDir' is not checked (internal/roles/cve_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/roles/cve_test.go`
Lines: 559
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `filepath.WalkDir` is not checked
```

Source, line 559 (untrusted):
```text
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
```

Files: `internal/roles/cve_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.RemoveAll' is not checked (internal/roles/docs_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/roles/docs_test.go`
Lines: 318
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.RemoveAll` is not checked
```

Source, line 318 (untrusted):
```text
		os.RemoveAll(docscanDir)
```

Files: `internal/roles/docs_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.WriteFile' is not checked (internal/roles/errcodes_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/roles/errcodes_test.go`
Lines: 357
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.WriteFile` is not checked
```

Source, line 357 (untrusted):
```text
			os.WriteFile(sp, st, 0o644)
```

Files: `internal/roles/errcodes_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.Remove' is not checked (internal/roles/lts_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/roles/lts_test.go`
Lines: 2201, 2277
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.Remove` is not checked
```

Source, line 2201 (untrusted):
```text
			os.Remove(filepath.Join(e.bin, n))
```

Files: `internal/roles/lts_test.go`

</details>

<details><summary>errcheck: Error return value of 'dec.Token' is not checked (internal/roles/roles_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/roles/roles_test.go`
Lines: 329, 331, 332
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `dec.Token` is not checked
```

Source, line 329 (untrusted):
```text
		dec.Token()
```

Files: `internal/roles/roles_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.Mkdir' is not checked (internal/roles/trufflehog_history_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/roles/trufflehog_history_test.go`
Lines: 211
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.Mkdir` is not checked
```

Source, line 211 (untrusted):
```text
	os.Mkdir(tmp, 0o755)
```

Files: `internal/roles/trufflehog_history_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.WriteFile' is not checked (internal/roles/trufflehog_history_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/roles/trufflehog_history_test.go`
Lines: 200
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.WriteFile` is not checked
```

Source, line 200 (untrusted):
```text
	os.WriteFile(filepath.Join(src, "creds.txt"), []byte(body), 0o644)
```

Files: `internal/roles/trufflehog_history_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.MkdirAll' is not checked (internal/roles/trufflehog_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/roles/trufflehog_test.go`
Lines: 88
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.MkdirAll` is not checked
```

Source, line 88 (untrusted):
```text
		os.MkdirAll(filepath.Dir(p), 0o755)
```

Files: `internal/roles/trufflehog_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.WriteFile' is not checked (internal/roles/trufflehog_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/roles/trufflehog_test.go`
Lines: 217, 219
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.WriteFile` is not checked
```

Source, line 217 (untrusted):
```text
					os.WriteFile(filepath.Join(cp, n), b, 0o755)
```

Files: `internal/roles/trufflehog_test.go`

</details>

