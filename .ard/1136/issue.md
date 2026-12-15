---
role: lint
status: done
attempt: 1
---
# lint: findings in staticcheck/QF1008:internal/scanner

Issue #1136, filed by the `lint` scanner from `8a78f8859c89fd5d89f3a44b6b27042d5fa01f05`.

## Findings

<!-- ard:findings -->
- [ ] staticcheck/QF1008: could remove embedded field "ExecDeps" from selector (internal/scanner/engine_agent.go) <!-- ard:fp=lint:staticcheck/QF1008:internal/scanner/engine_agent.go:could%20remove%20embedded%20field%20%22ExecDeps%22%20from%20selector sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>staticcheck/QF1008: could remove embedded field "ExecDeps" from selector (internal/scanner/engine_agent.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/QF1008`
File: `internal/scanner/engine_agent.go`
Lines: 68
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
QF1008: could remove embedded field "ExecDeps" from selector
```

Source, line 68 (untrusted):
```text
	d.ExecDeps = d.ExecDeps.withDefaults()
```

Files: `internal/scanner/engine_agent.go`

</details>

