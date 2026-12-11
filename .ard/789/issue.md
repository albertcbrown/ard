---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/agent/kimi

Issue #789, filed by the `lint` scanner from `153066968e69fc3ace577449cda1d298a52f1d3b`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/agent/kimi/display_test.go) <!-- ard:fp=lint:errcheck:internal/agent/kimi/display_test.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/agent/kimi/parse_test.go) <!-- ard:fp=lint:errcheck:internal/agent/kimi/parse_test.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/agent/kimi/display_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/agent/kimi/display_test.go`
Lines: 18
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 18 (untrusted):
```text
	defer f.Close()
```

Files: `internal/agent/kimi/display_test.go`

</details>

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/agent/kimi/parse_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/agent/kimi/parse_test.go`
Lines: 20
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 20 (untrusted):
```text
	defer f.Close()
```

Files: `internal/agent/kimi/parse_test.go`

</details>

