---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/state/scannerdb

Issue #1064, filed by the `lint` scanner from `78ad75ec0a8f3a0bf908b8dc7446c163e79759b3`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'db.Close' is not checked (internal/state/scannerdb/db.go) <!-- ard:fp=lint:errcheck:internal/state/scannerdb/db.go:Error%20return%20value%20of%20%60db.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'd.Close' is not checked (internal/state/scannerdb/db_test.go) <!-- ard:fp=lint:errcheck:internal/state/scannerdb/db_test.go:Error%20return%20value%20of%20%60d.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'db.Close' is not checked (internal/state/scannerdb/db_test.go) <!-- ard:fp=lint:errcheck:internal/state/scannerdb/db_test.go:Error%20return%20value%20of%20%60db.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'other.Close' is not checked (internal/state/scannerdb/db_test.go) <!-- ard:fp=lint:errcheck:internal/state/scannerdb/db_test.go:Error%20return%20value%20of%20%60other.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'r.Close' is not checked (internal/state/scannerdb/db_test.go) <!-- ard:fp=lint:errcheck:internal/state/scannerdb/db_test.go:Error%20return%20value%20of%20%60r.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'r2.Close' is not checked (internal/state/scannerdb/db_test.go) <!-- ard:fp=lint:errcheck:internal/state/scannerdb/db_test.go:Error%20return%20value%20of%20%60r2.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'raw.Close' is not checked (internal/state/scannerdb/db_test.go) <!-- ard:fp=lint:errcheck:internal/state/scannerdb/db_test.go:Error%20return%20value%20of%20%60raw.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'rows.Close' is not checked (internal/state/scannerdb/db_test.go) <!-- ard:fp=lint:errcheck:internal/state/scannerdb/db_test.go:Error%20return%20value%20of%20%60rows.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'rows.Close' is not checked (internal/state/scannerdb/findings.go) <!-- ard:fp=lint:errcheck:internal/state/scannerdb/findings.go:Error%20return%20value%20of%20%60rows.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'rows.Close' is not checked (internal/state/scannerdb/runs.go) <!-- ard:fp=lint:errcheck:internal/state/scannerdb/runs.go:Error%20return%20value%20of%20%60rows.Close%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'db.Close' is not checked (internal/state/scannerdb/db.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/state/scannerdb/db.go`
Lines: 66, 70
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `db.Close` is not checked
```

Source, line 66 (untrusted):
```text
		db.Close()
```

Files: `internal/state/scannerdb/db.go`

</details>

<details><summary>errcheck: Error return value of 'd.Close' is not checked (internal/state/scannerdb/db_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/state/scannerdb/db_test.go`
Lines: 36, 91, 345, 410
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `d.Close` is not checked
```

Source, line 36 (untrusted):
```text
	t.Cleanup(func() { d.Close() })
```

Files: `internal/state/scannerdb/db_test.go`

</details>

<details><summary>errcheck: Error return value of 'db.Close' is not checked (internal/state/scannerdb/db_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/state/scannerdb/db_test.go`
Lines: 227
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `db.Close` is not checked
```

Source, line 227 (untrusted):
```text
	defer db.Close()
```

Files: `internal/state/scannerdb/db_test.go`

</details>

<details><summary>errcheck: Error return value of 'other.Close' is not checked (internal/state/scannerdb/db_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/state/scannerdb/db_test.go`
Lines: 300
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `other.Close` is not checked
```

Source, line 300 (untrusted):
```text
	defer other.Close()
```

Files: `internal/state/scannerdb/db_test.go`

</details>

<details><summary>errcheck: Error return value of 'r.Close' is not checked (internal/state/scannerdb/db_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/state/scannerdb/db_test.go`
Lines: 293
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `r.Close` is not checked
```

Source, line 293 (untrusted):
```text
	defer r.Close()
```

Files: `internal/state/scannerdb/db_test.go`

</details>

<details><summary>errcheck: Error return value of 'r2.Close' is not checked (internal/state/scannerdb/db_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/state/scannerdb/db_test.go`
Lines: 275
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `r2.Close` is not checked
```

Source, line 275 (untrusted):
```text
	defer r2.Close()
```

Files: `internal/state/scannerdb/db_test.go`

</details>

<details><summary>errcheck: Error return value of 'raw.Close' is not checked (internal/state/scannerdb/db_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/state/scannerdb/db_test.go`
Lines: 404
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `raw.Close` is not checked
```

Source, line 404 (untrusted):
```text
	raw.Close()
```

Files: `internal/state/scannerdb/db_test.go`

</details>

<details><summary>errcheck: Error return value of 'rows.Close' is not checked (internal/state/scannerdb/db_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/state/scannerdb/db_test.go`
Lines: 51, 232
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `rows.Close` is not checked
```

Source, line 51 (untrusted):
```text
	defer rows.Close()
```

Files: `internal/state/scannerdb/db_test.go`

</details>

<details><summary>errcheck: Error return value of 'rows.Close' is not checked (internal/state/scannerdb/findings.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/state/scannerdb/findings.go`
Lines: 74, 127
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `rows.Close` is not checked
```

Source, line 74 (untrusted):
```text
	defer rows.Close()
```

Files: `internal/state/scannerdb/findings.go`

</details>

<details><summary>errcheck: Error return value of 'rows.Close' is not checked (internal/state/scannerdb/runs.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/state/scannerdb/runs.go`
Lines: 83
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `rows.Close` is not checked
```

Source, line 83 (untrusted):
```text
	defer rows.Close()
```

Files: `internal/state/scannerdb/runs.go`

</details>

