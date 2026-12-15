---
role: lint
status: done
attempt: 1
---
# lint: findings in staticcheck/QF1001:internal/config

Issue #1104, filed by the `lint` scanner from `6f8733894979bd1927b17ede05a68fc9bf410a7b`.

## Findings

<!-- ard:findings -->
- [ ] staticcheck/QF1001: could apply De Morgan's law (internal/config/network_test.go) <!-- ard:fp=lint:staticcheck/QF1001:internal/config/network_test.go:could%20apply%20De%20Morgan%27s%20law sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>staticcheck/QF1001: could apply De Morgan's law (internal/config/network_test.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/QF1001`
File: `internal/config/network_test.go`
Lines: 11
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
QF1001: could apply De Morgan's law
```

Source, line 11 (untrusted):
```text
		want := !(r.Kind == KindScanner && r.Name == "cve" || r.Kind == KindTriage && r.Name == "lead" || r.Kind == KindWorker && r.Name == "engineer")
```

Files: `internal/config/network_test.go`

</details>

