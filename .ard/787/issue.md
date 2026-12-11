---
role: lint
status: done
attempt: 1
---
# lint: findings in staticcheck/SA4006:internal/ui

Issue #787, filed by the `lint` scanner from `153066968e69fc3ace577449cda1d298a52f1d3b`.

## Findings

<!-- ard:findings -->
- [ ] staticcheck/SA4006: this value of m is never used (internal/ui/hold_test.go) <!-- ard:fp=lint:staticcheck/SA4006:internal/ui/hold_test.go:this%20value%20of%20m%20is%20never%20used sev=medium -->
<!-- /ard:findings -->

## Details

<details><summary>staticcheck/SA4006: this value of m is never used (internal/ui/hold_test.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/SA4006`
File: `internal/ui/hold_test.go`
Lines: 171
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
SA4006: this value of m is never used
```

Source, line 171 (untrusted):
```text
	m = n.(Model)
```

Files: `internal/ui/hold_test.go`

</details>

