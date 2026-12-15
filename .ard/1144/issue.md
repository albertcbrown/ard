---
role: lint
status: done
attempt: 1
---
# lint: findings in staticcheck/ST1013:internal/executor/kube

Issue #1144, filed by the `lint` scanner from `8a78f8859c89fd5d89f3a44b6b27042d5fa01f05`.

## Findings

<!-- ard:findings -->
- [ ] staticcheck/ST1013: should use constant http.StatusUnauthorized instead of numeric literal 401 (internal/executor/kube/kube_test.go) <!-- ard:fp=lint:staticcheck/ST1013:internal/executor/kube/kube_test.go:should%20use%20constant%20http.StatusUnauthorized%20instead%20of%20numeric%20literal%20N sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>staticcheck/ST1013: should use constant http.StatusUnauthorized instead of numeric literal 401 (internal/executor/kube/kube_test.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/ST1013`
File: `internal/executor/kube/kube_test.go`
Lines: 72
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
ST1013: should use constant http.StatusUnauthorized instead of numeric literal 401
```

Source, line 72 (untrusted):
```text
			http.Error(w, "no", 401)
```

Files: `internal/executor/kube/kube_test.go`

</details>

