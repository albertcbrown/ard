---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/configsrc

Issue #817, filed by the `lint` scanner from `d23f6503affef5c16a667e6ce6c8343c5fff1807`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'os.RemoveAll' is not checked (internal/configsrc/configsrc.go) <!-- ard:fp=lint:errcheck:internal/configsrc/configsrc.go:Error%20return%20value%20of%20%60os.RemoveAll%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'os.RemoveAll' is not checked (internal/configsrc/configsrc.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/configsrc/configsrc.go`
Lines: 273
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.RemoveAll` is not checked
```

Source, line 273 (untrusted):
```text
	defer os.RemoveAll(ex)
```

Files: `internal/configsrc/configsrc.go`

</details>

