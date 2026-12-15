---
role: lint
status: done
attempt: 1
---
# lint: findings in staticcheck/QF1002:internal/config

Issue #1109, filed by the `lint` scanner from `6f8733894979bd1927b17ede05a68fc9bf410a7b`.

## Findings

<!-- ard:findings -->
- [ ] staticcheck/QF1002: could use tagged switch on e.Key (internal/config/errors.go) <!-- ard:fp=lint:staticcheck/QF1002:internal/config/errors.go:could%20use%20tagged%20switch%20on%20e.Key sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>staticcheck/QF1002: could use tagged switch on e.Key (internal/config/errors.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/QF1002`
File: `internal/config/errors.go`
Lines: 17
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
QF1002: could use tagged switch on e.Key
```

Source, line 17 (untrusted):
```text
	switch {
```

Files: `internal/config/errors.go`

</details>

