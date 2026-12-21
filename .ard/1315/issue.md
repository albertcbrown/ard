---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/scanner

Issue #1315, filed by the `lint` scanner from `a7dc2066cf7c7d9ad0f9c82602c0741e0d0f1a55`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'db.Close' is not checked (internal/scanner/synthetic_open_test.go) <!-- ard:fp=lint:errcheck:internal/scanner/synthetic_open_test.go:Error%20return%20value%20of%20%60db.Close%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'db.Close' is not checked (internal/scanner/synthetic_open_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/scanner/synthetic_open_test.go`
Lines: 40, 86
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `db.Close` is not checked
```

Source, line 40 (untrusted):
```text
			t.Cleanup(func() { db.Close() })
```

Files: `internal/scanner/synthetic_open_test.go`

</details>

