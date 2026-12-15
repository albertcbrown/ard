---
role: lint
status: done
attempt: 1
---
# lint: findings in staticcheck/QF1001:internal/timefmt

Issue #1107, filed by the `lint` scanner from `6f8733894979bd1927b17ede05a68fc9bf410a7b`.

## Findings

<!-- ard:findings -->
- [ ] staticcheck/QF1001: could apply De Morgan's law (internal/timefmt/timefmt_test.go) <!-- ard:fp=lint:staticcheck/QF1001:internal/timefmt/timefmt_test.go:could%20apply%20De%20Morgan%27s%20law sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>staticcheck/QF1001: could apply De Morgan's law (internal/timefmt/timefmt_test.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/QF1001`
File: `internal/timefmt/timefmt_test.go`
Lines: 92
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
QF1001: could apply De Morgan's law
```

Source, line 92 (untrusted):
```text
	if !strings.Contains(buf.String(), "time=") || !(strings.Contains(buf.String(), "-08:00") || strings.Contains(buf.String(), "-07:00")) {
```

Files: `internal/timefmt/timefmt_test.go`

</details>

