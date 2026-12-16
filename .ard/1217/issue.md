---
role: lint
status: done
attempt: 1
---
# lint: findings in unused:internal/merger

Issue #1217, filed by the `lint` scanner from `519eee4a8620f58434413435422be8bdb4aa4ef4`.

## Findings

<!-- ard:findings -->
- [ ] unused: type facts is unused (internal/merger/candidates.go) <!-- ard:fp=lint:unused:internal/merger/candidates.go:type%20facts%20is%20unused sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>unused: type facts is unused (internal/merger/candidates.go)</summary>

Linter: `unused`   Rule: `unused`
File: `internal/merger/candidates.go`
Lines: 16
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
type facts is unused
```

Source, line 16 (untrusted):
```text
type facts struct {
```

Files: `internal/merger/candidates.go`

</details>

