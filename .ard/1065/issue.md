---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/state/sqlitex

Issue #1065, filed by the `lint` scanner from `78ad75ec0a8f3a0bf908b8dc7446c163e79759b3`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'rows.Close' is not checked (internal/state/sqlitex/migrate.go) <!-- ard:fp=lint:errcheck:internal/state/sqlitex/migrate.go:Error%20return%20value%20of%20%60rows.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'db.Close' is not checked (internal/state/sqlitex/migrate_test.go) <!-- ard:fp=lint:errcheck:internal/state/sqlitex/migrate_test.go:Error%20return%20value%20of%20%60db.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'db.Close' is not checked (internal/state/sqlitex/open.go) <!-- ard:fp=lint:errcheck:internal/state/sqlitex/open.go:Error%20return%20value%20of%20%60db.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'db.Close' is not checked (internal/state/sqlitex/open_test.go) <!-- ard:fp=lint:errcheck:internal/state/sqlitex/open_test.go:Error%20return%20value%20of%20%60db.Close%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'rows.Close' is not checked (internal/state/sqlitex/migrate.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/state/sqlitex/migrate.go`
Lines: 89, 98, 101
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `rows.Close` is not checked
```

Source, line 89 (untrusted):
```text
			rows.Close()
```

Files: `internal/state/sqlitex/migrate.go`

</details>

<details><summary>errcheck: Error return value of 'db.Close' is not checked (internal/state/sqlitex/migrate_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/state/sqlitex/migrate_test.go`
Lines: 21, 135
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `db.Close` is not checked
```

Source, line 21 (untrusted):
```text
	t.Cleanup(func() { db.Close() })
```

Files: `internal/state/sqlitex/migrate_test.go`

</details>

<details><summary>errcheck: Error return value of 'db.Close' is not checked (internal/state/sqlitex/open.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/state/sqlitex/open.go`
Lines: 47, 61, 66, 73, 77
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `db.Close` is not checked
```

Source, line 47 (untrusted):
```text
		db.Close()
```

Files: `internal/state/sqlitex/open.go`

</details>

<details><summary>errcheck: Error return value of 'db.Close' is not checked (internal/state/sqlitex/open_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/state/sqlitex/open_test.go`
Lines: 24
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `db.Close` is not checked
```

Source, line 24 (untrusted):
```text
	defer db.Close()
```

Files: `internal/state/sqlitex/open_test.go`

</details>

