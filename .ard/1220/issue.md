---
role: lint
status: done
attempt: 1
---
# lint: findings in unused:internal/ui

Issue #1220, filed by the `lint` scanner from `519eee4a8620f58434413435422be8bdb4aa4ef4`.

## Findings

<!-- ard:findings -->
- [ ] unused: var ilSortNames is unused (internal/ui/issuelist.go) <!-- ard:fp=lint:unused:internal/ui/issuelist.go:var%20ilSortNames%20is%20unused sev=low -->
- [ ] unused: func (*logViewport).resetX is unused (internal/ui/logview.go) <!-- ard:fp=lint:unused:internal/ui/logview.go:func%20%28%2AlogViewport%29.resetX%20is%20unused sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>unused: var ilSortNames is unused (internal/ui/issuelist.go)</summary>

Linter: `unused`   Rule: `unused`
File: `internal/ui/issuelist.go`
Lines: 39
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
var ilSortNames is unused
```

Source, line 39 (untrusted):
```text
var ilSortNames = [ilSortCount]string{"#", "Title", "Status", "Cost", "Updated"}
```

Files: `internal/ui/issuelist.go`

</details>

<details><summary>unused: func (*logViewport).resetX is unused (internal/ui/logview.go)</summary>

Linter: `unused`   Rule: `unused`
File: `internal/ui/logview.go`
Lines: 76
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
func (*logViewport).resetX is unused
```

Source, line 76 (untrusted):
```text
func (v *logViewport) resetX() { v.hoff = 0 }
```

Files: `internal/ui/logview.go`

</details>

