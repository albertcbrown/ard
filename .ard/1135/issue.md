---
role: lint
status: done
attempt: 1
---
# lint: findings in staticcheck/QF1008:internal/merger

Issue #1135, filed by the `lint` scanner from `8a78f8859c89fd5d89f3a44b6b27042d5fa01f05`.

## Findings

<!-- ard:findings -->
- [ ] staticcheck/QF1008: could remove embedded field "Store" from selector (internal/merger/loop_test.go) <!-- ard:fp=lint:staticcheck/QF1008:internal/merger/loop_test.go:could%20remove%20embedded%20field%20%22Store%22%20from%20selector sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>staticcheck/QF1008: could remove embedded field "Store" from selector (internal/merger/loop_test.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/QF1008`
File: `internal/merger/loop_test.go`
Lines: 516
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
QF1008: could remove embedded field "Store" from selector
```

Source, line 516 (untrusted):
```text
		if _, cerr := c.Store.CreateJob(ctx, state.NewJob{Stage: "review", Role: reviewer, Issue: c.p.issue, PR: c.p.n, Branch: c.p.branch}); cerr != nil {
```

Files: `internal/merger/loop_test.go`

</details>

