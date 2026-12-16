---
role: lint
status: done
attempt: 1
---
# lint: findings in unused:internal/worker

Issue #1221, filed by the `lint` scanner from `519eee4a8620f58434413435422be8bdb4aa4ef4`.

## Findings

<!-- ard:findings -->
- [ ] unused: field noWorkers is unused (internal/worker/loop.go) <!-- ard:fp=lint:unused:internal/worker/loop.go:field%20noWorkers%20is%20unused sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>unused: field noWorkers is unused (internal/worker/loop.go)</summary>

Linter: `unused`   Rule: `unused`
File: `internal/worker/loop.go`
Lines: 160
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
field noWorkers is unused
```

Source, line 160 (untrusted):
```text
	noWorkers bool
```

Files: `internal/worker/loop.go`

</details>

