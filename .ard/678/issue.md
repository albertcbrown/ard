---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/committer

Issue #678, filed by the `lint` scanner from `bf8be7de0df3d432fb1a225bf32c33aa62ac7b2b`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'd.Close' is not checked (internal/committer/init_test.go) <!-- ard:fp=lint:errcheck:internal/committer/init_test.go:Error%20return%20value%20of%20%60d.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/committer/request.go) <!-- ard:fp=lint:errcheck:internal/committer/request.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'd.Close' is not checked (internal/committer/init_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/committer/init_test.go`
Lines: 248
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `d.Close` is not checked
```

Source, line 248 (untrusted):
```text
	defer d.Close()
```

Files: `internal/committer/init_test.go`

</details>

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/committer/request.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/committer/request.go`
Lines: 142
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 142 (untrusted):
```text
	defer f.Close()
```

Files: `internal/committer/request.go`

</details>

