---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/reaper

Issue #1275, filed by the `lint` scanner from `ce4554be4c71b14e7fa5467e481da9d9dc0d9733`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'workspace.RemoveAllWritable' is not checked (internal/reaper/sweep_test.go) <!-- ard:fp=lint:errcheck:internal/reaper/sweep_test.go:Error%20return%20value%20of%20%60workspace.RemoveAllWritable%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'workspace.RemoveAllWritable' is not checked (internal/reaper/sweep_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/reaper/sweep_test.go`
Lines: 104
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `workspace.RemoveAllWritable` is not checked
```

Source, line 104 (untrusted):
```text
					workspace.RemoveAllWritable(p)
```

Files: `internal/reaper/sweep_test.go`

</details>

