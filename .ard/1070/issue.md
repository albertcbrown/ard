---
role: lint
status: done
attempt: 1
---
# lint: findings in ineffassign:internal/ui

Issue #1070, filed by the `lint` scanner from `78ad75ec0a8f3a0bf908b8dc7446c163e79759b3`.

## Findings

<!-- ard:findings -->
- [ ] ineffassign: ineffectual assignment to title (internal/ui/detail.go) <!-- ard:fp=lint:ineffassign:internal/ui/detail.go:ineffectual%20assignment%20to%20title sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>ineffassign: ineffectual assignment to title (internal/ui/detail.go)</summary>

Linter: `ineffassign`   Rule: `ineffassign`
File: `internal/ui/detail.go`
Lines: 303
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
ineffectual assignment to title
```

Source, line 303 (untrusted):
```text
		title = "#" + fmt.Sprint(n)
```

Files: `internal/ui/detail.go`

</details>

