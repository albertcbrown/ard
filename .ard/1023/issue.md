---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/labels/labelsync

Issue #1023, filed by the `lint` scanner from `fa5f853dce1cb2029dd56640aff14d101dfe921e`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/labels/labelsync/cmd.go) <!-- ard:fp=lint:errcheck:internal/labels/labelsync/cmd.go:Error%20return%20value%20of%20%60fmt.Fprintf%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/labels/labelsync/cmd.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/labels/labelsync/cmd.go`
Lines: 106, 135, 139
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprintf` is not checked
```

Source, line 106 (untrusted):
```text
		fmt.Fprintf(w, "%s%s%s\n", verb, strings.Repeat(" ", pad), rest)
```

Files: `internal/labels/labelsync/cmd.go`

</details>

