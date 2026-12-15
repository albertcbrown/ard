---
role: lint
status: done
attempt: 1
---
# lint: findings in staticcheck/QF1008:internal/scanner/stale

Issue #1137, filed by the `lint` scanner from `8a78f8859c89fd5d89f3a44b6b27042d5fa01f05`.

## Findings

<!-- ard:findings -->
- [ ] staticcheck/QF1008: could remove embedded field "Fake" from selector (internal/scanner/stale/stale_test.go) <!-- ard:fp=lint:staticcheck/QF1008:internal/scanner/stale/stale_test.go:could%20remove%20embedded%20field%20%22Fake%22%20from%20selector sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>staticcheck/QF1008: could remove embedded field "Fake" from selector (internal/scanner/stale/stale_test.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/QF1008`
File: `internal/scanner/stale/stale_test.go`
Lines: 215
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
QF1008: could remove embedded field "Fake" from selector
```

Source, line 215 (untrusted):
```text
	_ = r.Fake.AddLabels(ctx, n, r.label)
```

Files: `internal/scanner/stale/stale_test.go`

</details>

