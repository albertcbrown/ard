---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/jobpost

Issue #1006, filed by the `lint` scanner from `2f9711c050a14933a3a044080a008fbf86a12bad`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/jobpost/post.go) <!-- ard:fp=lint:errcheck:internal/jobpost/post.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'srv.Close' is not checked (internal/jobpost/post.go) <!-- ard:fp=lint:errcheck:internal/jobpost/post.go:Error%20return%20value%20of%20%60srv.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'busy.Close' is not checked (internal/jobpost/post_test.go) <!-- ard:fp=lint:errcheck:internal/jobpost/post_test.go:Error%20return%20value%20of%20%60busy.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'first.Body.Close' is not checked (internal/jobpost/post_test.go) <!-- ard:fp=lint:errcheck:internal/jobpost/post_test.go:Error%20return%20value%20of%20%60first.Body.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.Chmod' is not checked (internal/jobpost/post_test.go) <!-- ard:fp=lint:errcheck:internal/jobpost/post_test.go:Error%20return%20value%20of%20%60os.Chmod%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.MkdirAll' is not checked (internal/jobpost/post_test.go) <!-- ard:fp=lint:errcheck:internal/jobpost/post_test.go:Error%20return%20value%20of%20%60os.MkdirAll%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.Remove' is not checked (internal/jobpost/post_test.go) <!-- ard:fp=lint:errcheck:internal/jobpost/post_test.go:Error%20return%20value%20of%20%60os.Remove%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.WriteFile' is not checked (internal/jobpost/post_test.go) <!-- ard:fp=lint:errcheck:internal/jobpost/post_test.go:Error%20return%20value%20of%20%60os.WriteFile%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'resp.Body.Close' is not checked (internal/jobpost/post_test.go) <!-- ard:fp=lint:errcheck:internal/jobpost/post_test.go:Error%20return%20value%20of%20%60resp.Body.Close%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/jobpost/post.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/jobpost/post.go`
Lines: 63
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 63 (untrusted):
```text
	defer f.Close()
```

Files: `internal/jobpost/post.go`

</details>

<details><summary>errcheck: Error return value of 'srv.Close' is not checked (internal/jobpost/post.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/jobpost/post.go`
Lines: 96
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `srv.Close` is not checked
```

Source, line 96 (untrusted):
```text
		srv.Close()
```

Files: `internal/jobpost/post.go`

</details>

<details><summary>errcheck: Error return value of 'busy.Close' is not checked (internal/jobpost/post_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/jobpost/post_test.go`
Lines: 190
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `busy.Close` is not checked
```

Source, line 190 (untrusted):
```text
	defer busy.Close()
```

Files: `internal/jobpost/post_test.go`

</details>

<details><summary>errcheck: Error return value of 'first.Body.Close' is not checked (internal/jobpost/post_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/jobpost/post_test.go`
Lines: 153
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `first.Body.Close` is not checked
```

Source, line 153 (untrusted):
```text
		defer first.Body.Close()
```

Files: `internal/jobpost/post_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.Chmod' is not checked (internal/jobpost/post_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/jobpost/post_test.go`
Lines: 101, 102, 111, 115
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.Chmod` is not checked
```

Source, line 101 (untrusted):
```text
		os.Chmod(r.work, 0o000) // a read before auth would fail loudly
```

Files: `internal/jobpost/post_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.MkdirAll' is not checked (internal/jobpost/post_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/jobpost/post_test.go`
Lines: 35, 36
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.MkdirAll` is not checked
```

Source, line 35 (untrusted):
```text
	os.MkdirAll(r.work, 0o755)
```

Files: `internal/jobpost/post_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.Remove' is not checked (internal/jobpost/post_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/jobpost/post_test.go`
Lines: 186
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.Remove` is not checked
```

Source, line 186 (untrusted):
```text
	os.Remove(filepath.Join(dir, jobpod.ItemResultKey))
```

Files: `internal/jobpost/post_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.WriteFile' is not checked (internal/jobpost/post_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/jobpost/post_test.go`
Lines: 68, 69, 70, 71, 72, 146, 182, 187
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.WriteFile` is not checked
```

Source, line 68 (untrusted):
```text
	os.WriteFile(filepath.Join(r.work, "a.txt"), []byte("A"), 0o644)
```

Files: `internal/jobpost/post_test.go`

</details>

<details><summary>errcheck: Error return value of 'resp.Body.Close' is not checked (internal/jobpost/post_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/jobpost/post_test.go`
Lines: 61
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `resp.Body.Close` is not checked
```

Source, line 61 (untrusted):
```text
	defer resp.Body.Close()
```

Files: `internal/jobpost/post_test.go`

</details>

