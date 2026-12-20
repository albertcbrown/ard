---
role: lint
status: done
attempt: 1
---
# lint: findings in unused:internal/reaper

Issue #1276, filed by the `lint` scanner from `ce4554be4c71b14e7fa5467e481da9d9dc0d9733`.

## Findings

<!-- ard:findings -->
- [ ] unused: field now is unused (internal/reaper/sweep_test.go) <!-- ard:fp=lint:unused:internal/reaper/sweep_test.go:field%20now%20is%20unused sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>unused: field now is unused (internal/reaper/sweep_test.go)</summary>

Linter: `unused`   Rule: `unused`
File: `internal/reaper/sweep_test.go`
Lines: 18
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
field now is unused
```

Source, line 18 (untrusted):
```text
	now func() time.Time
```

Files: `internal/reaper/sweep_test.go`

</details>

