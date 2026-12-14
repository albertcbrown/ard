---
role: lint
status: done
attempt: 1
---
# lint: findings in ineffassign:internal/worker

Issue #1071, filed by the `lint` scanner from `78ad75ec0a8f3a0bf908b8dc7446c163e79759b3`.

## Findings

<!-- ard:findings -->
- [ ] ineffassign: ineffectual assignment to perr (internal/worker/run.go) <!-- ard:fp=lint:ineffassign:internal/worker/run.go:ineffectual%20assignment%20to%20perr sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>ineffassign: ineffectual assignment to perr (internal/worker/run.go)</summary>

Linter: `ineffassign`   Rule: `ineffassign`
File: `internal/worker/run.go`
Lines: 667
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
ineffectual assignment to perr
```

Source, line 667 (untrusted):
```text
			rf, perr, ok = jb.peekRole(s.h)
```

Files: `internal/worker/run.go`

</details>

