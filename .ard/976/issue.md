---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/gitx

Issue #976, filed by the `lint` scanner from `4b4bcfc7500c1c9d20cafdf3e9fe7403e155584e`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'os.MkdirAll' is not checked (internal/gitx/checkout_test.go) <!-- ard:fp=lint:errcheck:internal/gitx/checkout_test.go:Error%20return%20value%20of%20%60os.MkdirAll%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.WriteFile' is not checked (internal/gitx/checkout_test.go) <!-- ard:fp=lint:errcheck:internal/gitx/checkout_test.go:Error%20return%20value%20of%20%60os.WriteFile%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/gitx/inspect_test.go) <!-- ard:fp=lint:errcheck:internal/gitx/inspect_test.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 's.Close' is not checked (internal/gitx/inspect_test.go) <!-- ard:fp=lint:errcheck:internal/gitx/inspect_test.go:Error%20return%20value%20of%20%60s.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/gitx/local.go) <!-- ard:fp=lint:errcheck:internal/gitx/local.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'root.Close' is not checked (internal/gitx/local.go) <!-- ard:fp=lint:errcheck:internal/gitx/local.go:Error%20return%20value%20of%20%60root.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 's.Close' is not checked (internal/gitx/local.go) <!-- ard:fp=lint:errcheck:internal/gitx/local.go:Error%20return%20value%20of%20%60s.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'root.Close' is not checked (internal/gitx/snapshot.go) <!-- ard:fp=lint:errcheck:internal/gitx/snapshot.go:Error%20return%20value%20of%20%60root.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 's.Close' is not checked (internal/gitx/snapshot.go) <!-- ard:fp=lint:errcheck:internal/gitx/snapshot.go:Error%20return%20value%20of%20%60s.Close%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'os.MkdirAll' is not checked (internal/gitx/checkout_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/gitx/checkout_test.go`
Lines: 37
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.MkdirAll` is not checked
```

Source, line 37 (untrusted):
```text
	os.MkdirAll(hd, 0o755)
```

Files: `internal/gitx/checkout_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.WriteFile' is not checked (internal/gitx/checkout_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/gitx/checkout_test.go`
Lines: 38
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.WriteFile` is not checked
```

Source, line 38 (untrusted):
```text
	os.WriteFile(filepath.Join(hd, "post-checkout"), []byte("#!/bin/sh\ntouch "+hook+"\n"), 0o755)
```

Files: `internal/gitx/checkout_test.go`

</details>

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/gitx/inspect_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/gitx/inspect_test.go`
Lines: 215
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 215 (untrusted):
```text
		f.Close()
```

Files: `internal/gitx/inspect_test.go`

</details>

<details><summary>errcheck: Error return value of 's.Close' is not checked (internal/gitx/inspect_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/gitx/inspect_test.go`
Lines: 80, 133, 183, 237, 357, 385
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `s.Close` is not checked
```

Source, line 80 (untrusted):
```text
	defer s.Close()
```

Files: `internal/gitx/inspect_test.go`

</details>

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/gitx/local.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/gitx/local.go`
Lines: 631, 635
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 631 (untrusted):
```text
		f.Close()
```

Files: `internal/gitx/local.go`

</details>

<details><summary>errcheck: Error return value of 'root.Close' is not checked (internal/gitx/local.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/gitx/local.go`
Lines: 596
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `root.Close` is not checked
```

Source, line 596 (untrusted):
```text
	defer root.Close()
```

Files: `internal/gitx/local.go`

</details>

<details><summary>errcheck: Error return value of 's.Close' is not checked (internal/gitx/local.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/gitx/local.go`
Lines: 415
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `s.Close` is not checked
```

Source, line 415 (untrusted):
```text
	defer s.Close()
```

Files: `internal/gitx/local.go`

</details>

<details><summary>errcheck: Error return value of 'root.Close' is not checked (internal/gitx/snapshot.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/gitx/snapshot.go`
Lines: 299
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `root.Close` is not checked
```

Source, line 299 (untrusted):
```text
	defer root.Close()
```

Files: `internal/gitx/snapshot.go`

</details>

<details><summary>errcheck: Error return value of 's.Close' is not checked (internal/gitx/snapshot.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/gitx/snapshot.go`
Lines: 88, 92, 97, 102
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `s.Close` is not checked
```

Source, line 88 (untrusted):
```text
		s.Close()
```

Files: `internal/gitx/snapshot.go`

</details>

