---
role: lint
status: done
attempt: 1
---
# lint: findings in staticcheck/QF1002:internal/ui

Issue #1424, filed by the `lint` scanner from `14173d45c37ed4aa656fa8ad797ee5e23d5fc47d`.

## Findings

<!-- ard:findings -->
- [ ] staticcheck/QF1002: could use tagged switch on a (internal/ui/operator.go) <!-- ard:fp=lint:staticcheck/QF1002:internal/ui/operator.go:could%20use%20tagged%20switch%20on%20a sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>staticcheck/QF1002: could use tagged switch on a (internal/ui/operator.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/QF1002`
File: `internal/ui/operator.go`
Lines: 139
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
QF1002: could use tagged switch on a
```

Source, line 139 (untrusted):
```text
		switch {
```

Files: `internal/ui/operator.go`

</details>

