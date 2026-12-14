---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/closeout

Issue #914, filed by the `lint` scanner from `75bca37107119069a00627aa920e49a2184f9fc7`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/closeout/fetched.go) <!-- ard:fp=lint:errcheck:internal/closeout/fetched.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'root.Close' is not checked (internal/closeout/fetched.go) <!-- ard:fp=lint:errcheck:internal/closeout/fetched.go:Error%20return%20value%20of%20%60root.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.Mkdir' is not checked (internal/closeout/fetched_test.go) <!-- ard:fp=lint:errcheck:internal/closeout/fetched_test.go:Error%20return%20value%20of%20%60os.Mkdir%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.Symlink' is not checked (internal/closeout/fetched_test.go) <!-- ard:fp=lint:errcheck:internal/closeout/fetched_test.go:Error%20return%20value%20of%20%60os.Symlink%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/closeout/fetched.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/closeout/fetched.go`
Lines: 62
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 62 (untrusted):
```text
	defer f.Close()
```

Files: `internal/closeout/fetched.go`

</details>

<details><summary>errcheck: Error return value of 'root.Close' is not checked (internal/closeout/fetched.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/closeout/fetched.go`
Lines: 33
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `root.Close` is not checked
```

Source, line 33 (untrusted):
```text
	defer root.Close()
```

Files: `internal/closeout/fetched.go`

</details>

<details><summary>errcheck: Error return value of 'os.Mkdir' is not checked (internal/closeout/fetched_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/closeout/fetched_test.go`
Lines: 17
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.Mkdir` is not checked
```

Source, line 17 (untrusted):
```text
	os.Mkdir(filepath.Join(dir, "d"), 0o755)
```

Files: `internal/closeout/fetched_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.Symlink' is not checked (internal/closeout/fetched_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/closeout/fetched_test.go`
Lines: 18
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.Symlink` is not checked
```

Source, line 18 (untrusted):
```text
	os.Symlink("a.txt", filepath.Join(dir, "link"))
```

Files: `internal/closeout/fetched_test.go`

</details>

