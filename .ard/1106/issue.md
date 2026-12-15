---
role: lint
status: done
attempt: 1
---
# lint: findings in staticcheck/QF1001:internal/servecmd

Issue #1106, filed by the `lint` scanner from `6f8733894979bd1927b17ede05a68fc9bf410a7b`.

## Findings

<!-- ard:findings -->
- [ ] staticcheck/QF1001: could apply De Morgan's law (internal/servecmd/reaping_test.go) <!-- ard:fp=lint:staticcheck/QF1001:internal/servecmd/reaping_test.go:could%20apply%20De%20Morgan%27s%20law sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>staticcheck/QF1001: could apply De Morgan's law (internal/servecmd/reaping_test.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/QF1001`
File: `internal/servecmd/reaping_test.go`
Lines: 32
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
QF1001: could apply De Morgan's law
```

Source, line 32 (untrusted):
```text
	if resume < 0 || adopt < 0 || status < 0 || !(resume < adopt && adopt < status) {
```

Files: `internal/servecmd/reaping_test.go`

</details>

