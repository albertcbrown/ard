---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/state

Issue #1063, filed by the `lint` scanner from `78ad75ec0a8f3a0bf908b8dc7446c163e79759b3`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'rows.Close' is not checked (internal/state/costtables.go) <!-- ard:fp=lint:errcheck:internal/state/costtables.go:Error%20return%20value%20of%20%60rows.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'rows.Close' is not checked (internal/state/dependencies.go) <!-- ard:fp=lint:errcheck:internal/state/dependencies.go:Error%20return%20value%20of%20%60rows.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.Chmod' is not checked (internal/state/dir_test.go) <!-- ard:fp=lint:errcheck:internal/state/dir_test.go:Error%20return%20value%20of%20%60os.Chmod%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'rows.Close' is not checked (internal/state/events.go) <!-- ard:fp=lint:errcheck:internal/state/events.go:Error%20return%20value%20of%20%60rows.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'rows.Close' is not checked (internal/state/golden_test.go) <!-- ard:fp=lint:errcheck:internal/state/golden_test.go:Error%20return%20value%20of%20%60rows.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'rows.Close' is not checked (internal/state/jobs.go) <!-- ard:fp=lint:errcheck:internal/state/jobs.go:Error%20return%20value%20of%20%60rows.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'db.Close' is not checked (internal/state/reaper_test.go) <!-- ard:fp=lint:errcheck:internal/state/reaper_test.go:Error%20return%20value%20of%20%60db.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 's.Close' is not checked (internal/state/reaper_test.go) <!-- ard:fp=lint:errcheck:internal/state/reaper_test.go:Error%20return%20value%20of%20%60s.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 's2.Close' is not checked (internal/state/reaper_test.go) <!-- ard:fp=lint:errcheck:internal/state/reaper_test.go:Error%20return%20value%20of%20%60s2.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'db.Close' is not checked (internal/state/store.go) <!-- ard:fp=lint:errcheck:internal/state/store.go:Error%20return%20value%20of%20%60db.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 's.Close' is not checked (internal/state/store_test.go) <!-- ard:fp=lint:errcheck:internal/state/store_test.go:Error%20return%20value%20of%20%60s.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'rows.Close' is not checked (internal/state/usage.go) <!-- ard:fp=lint:errcheck:internal/state/usage.go:Error%20return%20value%20of%20%60rows.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 's.Close' is not checked (internal/state/usage_test.go) <!-- ard:fp=lint:errcheck:internal/state/usage_test.go:Error%20return%20value%20of%20%60s.Close%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'rows.Close' is not checked (internal/state/costtables.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/state/costtables.go`
Lines: 33, 76
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `rows.Close` is not checked
```

Source, line 33 (untrusted):
```text
	defer rows.Close()
```

Files: `internal/state/costtables.go`

</details>

<details><summary>errcheck: Error return value of 'rows.Close' is not checked (internal/state/dependencies.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/state/dependencies.go`
Lines: 54
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `rows.Close` is not checked
```

Source, line 54 (untrusted):
```text
	defer rows.Close()
```

Files: `internal/state/dependencies.go`

</details>

<details><summary>errcheck: Error return value of 'os.Chmod' is not checked (internal/state/dir_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/state/dir_test.go`
Lines: 71
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.Chmod` is not checked
```

Source, line 71 (untrusted):
```text
	defer os.Chmod(d, 0o700)
```

Files: `internal/state/dir_test.go`

</details>

<details><summary>errcheck: Error return value of 'rows.Close' is not checked (internal/state/events.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/state/events.go`
Lines: 160
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `rows.Close` is not checked
```

Source, line 160 (untrusted):
```text
	defer rows.Close()
```

Files: `internal/state/events.go`

</details>

<details><summary>errcheck: Error return value of 'rows.Close' is not checked (internal/state/golden_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/state/golden_test.go`
Lines: 28
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `rows.Close` is not checked
```

Source, line 28 (untrusted):
```text
	defer rows.Close()
```

Files: `internal/state/golden_test.go`

</details>

<details><summary>errcheck: Error return value of 'rows.Close' is not checked (internal/state/jobs.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/state/jobs.go`
Lines: 267, 423, 447, 544, 770, 813, 837, 904
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `rows.Close` is not checked
```

Source, line 267 (untrusted):
```text
	defer rows.Close()
```

Files: `internal/state/jobs.go`

</details>

<details><summary>errcheck: Error return value of 'db.Close' is not checked (internal/state/reaper_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/state/reaper_test.go`
Lines: 219
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `db.Close` is not checked
```

Source, line 219 (untrusted):
```text
	db.Close()
```

Files: `internal/state/reaper_test.go`

</details>

<details><summary>errcheck: Error return value of 's.Close' is not checked (internal/state/reaper_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/state/reaper_test.go`
Lines: 241
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `s.Close` is not checked
```

Source, line 241 (untrusted):
```text
	s.Close()
```

Files: `internal/state/reaper_test.go`

</details>

<details><summary>errcheck: Error return value of 's2.Close' is not checked (internal/state/reaper_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/state/reaper_test.go`
Lines: 246
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `s2.Close` is not checked
```

Source, line 246 (untrusted):
```text
	defer s2.Close()
```

Files: `internal/state/reaper_test.go`

</details>

<details><summary>errcheck: Error return value of 'db.Close' is not checked (internal/state/store.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/state/store.go`
Lines: 64, 68
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `db.Close` is not checked
```

Source, line 64 (untrusted):
```text
		db.Close()
```

Files: `internal/state/store.go`

</details>

<details><summary>errcheck: Error return value of 's.Close' is not checked (internal/state/store_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/state/store_test.go`
Lines: 35, 80, 296
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `s.Close` is not checked
```

Source, line 35 (untrusted):
```text
	t.Cleanup(func() { s.Close() })
```

Files: `internal/state/store_test.go`

</details>

<details><summary>errcheck: Error return value of 'rows.Close' is not checked (internal/state/usage.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/state/usage.go`
Lines: 148, 173, 233, 267, 333
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `rows.Close` is not checked
```

Source, line 148 (untrusted):
```text
	defer rows.Close()
```

Files: `internal/state/usage.go`

</details>

<details><summary>errcheck: Error return value of 's.Close' is not checked (internal/state/usage_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/state/usage_test.go`
Lines: 106, 158, 163, 240, 245
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `s.Close` is not checked
```

Source, line 106 (untrusted):
```text
	s.Close()
```

Files: `internal/state/usage_test.go`

</details>

