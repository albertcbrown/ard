---
role: lint
status: done
attempt: 1
---
# lint: findings in staticcheck/QF1008:internal/servecmd

Issue #1138, filed by the `lint` scanner from `8a78f8859c89fd5d89f3a44b6b27042d5fa01f05`.

## Findings

<!-- ard:findings -->
- [ ] staticcheck/QF1008: could remove embedded field "Globals" from selector (internal/servecmd/serve.go) <!-- ard:fp=lint:staticcheck/QF1008:internal/servecmd/serve.go:could%20remove%20embedded%20field%20%22Globals%22%20from%20selector sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>staticcheck/QF1008: could remove embedded field "Globals" from selector (internal/servecmd/serve.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/QF1008`
File: `internal/servecmd/serve.go`
Lines: 212
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
QF1008: could remove embedded field "Globals" from selector
```

Source, line 212 (untrusted):
```text
		fl, err := cli.NewLogger(e.Globals.LogLevel, lf)
```

Files: `internal/servecmd/serve.go`

</details>

