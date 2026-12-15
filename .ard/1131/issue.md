---
role: lint
status: done
attempt: 1
---
# lint: findings in staticcheck/QF1002:internal/executor/kube

Issue #1131, filed by the `lint` scanner from `8a78f8859c89fd5d89f3a44b6b27042d5fa01f05`.

## Findings

<!-- ard:findings -->
- [ ] staticcheck/QF1002: could use tagged switch on resp.StatusCode (internal/executor/kube/roleimage.go) <!-- ard:fp=lint:staticcheck/QF1002:internal/executor/kube/roleimage.go:could%20use%20tagged%20switch%20on%20resp.StatusCode sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>staticcheck/QF1002: could use tagged switch on resp.StatusCode (internal/executor/kube/roleimage.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/QF1002`
File: `internal/executor/kube/roleimage.go`
Lines: 258
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
QF1002: could use tagged switch on resp.StatusCode
```

Source, line 258 (untrusted):
```text
	switch {
```

Files: `internal/executor/kube/roleimage.go`

</details>

