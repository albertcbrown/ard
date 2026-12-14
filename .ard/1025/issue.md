---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/logtail

Issue #1025, filed by the `lint` scanner from `fa5f853dce1cb2029dd56640aff14d101dfe921e`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/logtail/logtail.go) <!-- ard:fp=lint:errcheck:internal/logtail/logtail.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.Remove' is not checked (internal/logtail/logtail.go) <!-- ard:fp=lint:errcheck:internal/logtail/logtail.go:Error%20return%20value%20of%20%60os.Remove%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/logtail/logtail.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/logtail/logtail.go`
Lines: 34
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 34 (untrusted):
```text
	defer f.Close()
```

Files: `internal/logtail/logtail.go`

</details>

<details><summary>errcheck: Error return value of 'os.Remove' is not checked (internal/logtail/logtail.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/logtail/logtail.go`
Lines: 61, 65, 107, 108
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.Remove` is not checked
```

Source, line 61 (untrusted):
```text
		os.Remove(tmp)
```

Files: `internal/logtail/logtail.go`

</details>

