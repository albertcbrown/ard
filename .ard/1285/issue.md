---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/ui

Issue #1285, filed by the `lint` scanner from `bb6b55d6a410a82bd11a2ff448da95917ff80bb6`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/ui/ctllog.go) <!-- ard:fp=lint:errcheck:internal/ui/ctllog.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/ui/ctllog.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/ui/ctllog.go`
Lines: 24
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 24 (untrusted):
```text
	defer f.Close()
```

Files: `internal/ui/ctllog.go`

</details>

