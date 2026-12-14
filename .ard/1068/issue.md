---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/ui

Issue #1068, filed by the `lint` scanner from `78ad75ec0a8f3a0bf908b8dc7446c163e79759b3`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'fmt.Sscanf' is not checked (internal/ui/related.go) <!-- ard:fp=lint:errcheck:internal/ui/related.go:Error%20return%20value%20of%20%60fmt.Sscanf%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'fmt.Sscanf' is not checked (internal/ui/related.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/ui/related.go`
Lines: 144
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Sscanf` is not checked
```

Source, line 144 (untrusted):
```text
		fmt.Sscanf(b.Name[i:], "#%d", &r.Number)
```

Files: `internal/ui/related.go`

</details>

