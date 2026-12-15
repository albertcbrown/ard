---
role: lint
status: done
attempt: 1
---
# lint: findings in staticcheck/QF1002:internal/ui

Issue #1132, filed by the `lint` scanner from `8a78f8859c89fd5d89f3a44b6b27042d5fa01f05`.

## Findings

<!-- ard:findings -->
- [ ] staticcheck/QF1002: could use tagged switch on m.view (internal/ui/keys.go) <!-- ard:fp=lint:staticcheck/QF1002:internal/ui/keys.go:could%20use%20tagged%20switch%20on%20m.view sev=low -->
- [ ] staticcheck/QF1002: could use tagged switch on i (internal/ui/view.go) <!-- ard:fp=lint:staticcheck/QF1002:internal/ui/view.go:could%20use%20tagged%20switch%20on%20i sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>staticcheck/QF1002: could use tagged switch on m.view (internal/ui/keys.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/QF1002`
File: `internal/ui/keys.go`
Lines: 356
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
QF1002: could use tagged switch on m.view
```

Source, line 356 (untrusted):
```text
		switch {
```

Files: `internal/ui/keys.go`

</details>

<details><summary>staticcheck/QF1002: could use tagged switch on i (internal/ui/view.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/QF1002`
File: `internal/ui/view.go`
Lines: 365
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
QF1002: could use tagged switch on i
```

Source, line 365 (untrusted):
```text
		switch {
```

Files: `internal/ui/view.go`

</details>

