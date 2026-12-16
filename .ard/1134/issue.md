---
role: lint
status: done
attempt: 1
---
# lint: findings in staticcheck/QF1008:internal/committer

Issue #1134, filed by the `lint` scanner from `8a78f8859c89fd5d89f3a44b6b27042d5fa01f05`.

## Findings

<!-- ard:findings -->
- [ ] staticcheck/QF1008: could remove embedded field "env" from selector (internal/committer/protected_test.go) <!-- ard:fp=lint:staticcheck/QF1008:internal/committer/protected_test.go:could%20remove%20embedded%20field%20%22env%22%20from%20selector sev=low -->
- [ ] staticcheck/QF1008: could remove embedded field "env" from selector (internal/committer/transient_test.go) <!-- ard:fp=lint:staticcheck/QF1008:internal/committer/transient_test.go:could%20remove%20embedded%20field%20%22env%22%20from%20selector sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>staticcheck/QF1008: could remove embedded field "env" from selector (internal/committer/protected_test.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/QF1008`
File: `internal/committer/protected_test.go`
Lines: 87
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
QF1008: could remove embedded field "env" from selector
```

Source, line 87 (untrusted):
```text
	g.Effects = c.env.live()
```

Files: `internal/committer/protected_test.go`

</details>

<details><summary>staticcheck/QF1008: could remove embedded field "env" from selector (internal/committer/transient_test.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/QF1008`
File: `internal/committer/transient_test.go`
Lines: 146
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
QF1008: could remove embedded field "env" from selector
```

Source, line 146 (untrusted):
```text
			f.Effects = c.env.live()
```

Files: `internal/committer/transient_test.go`

</details>

