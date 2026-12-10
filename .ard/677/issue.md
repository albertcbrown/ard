---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/closeout

Issue #677, filed by the `lint` scanner from `bf8be7de0df3d432fb1a225bf32c33aa62ac7b2b`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'dr.Close' is not checked (internal/closeout/closer_test.go) <!-- ard:fp=lint:errcheck:internal/closeout/closer_test.go:Error%20return%20value%20of%20%60dr.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'st.Close' is not checked (internal/closeout/env_test.go) <!-- ard:fp=lint:errcheck:internal/closeout/env_test.go:Error%20return%20value%20of%20%60st.Close%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'dr.Close' is not checked (internal/closeout/closer_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/closeout/closer_test.go`
Lines: 430
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `dr.Close` is not checked
```

Source, line 430 (untrusted):
```text
	defer dr.Close()
```

Files: `internal/closeout/closer_test.go`

</details>

<details><summary>errcheck: Error return value of 'st.Close' is not checked (internal/closeout/env_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/closeout/env_test.go`
Lines: 199
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `st.Close` is not checked
```

Source, line 199 (untrusted):
```text
	t.Cleanup(func() { st.Close() })
```

Files: `internal/closeout/env_test.go`

</details>

