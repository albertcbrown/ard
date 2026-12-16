---
role: lint
status: done
attempt: 1
---
# lint: findings in unused:internal/executor/workspace

Issue #1216, filed by the `lint` scanner from `519eee4a8620f58434413435422be8bdb4aa4ef4`.

## Findings

<!-- ard:findings -->
- [ ] unused: field nopGit is unused (internal/executor/workspace/prepare_test.go) <!-- ard:fp=lint:unused:internal/executor/workspace/prepare_test.go:field%20nopGit%20is%20unused sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>unused: field nopGit is unused (internal/executor/workspace/prepare_test.go)</summary>

Linter: `unused`   Rule: `unused`
File: `internal/executor/workspace/prepare_test.go`
Lines: 17
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
field nopGit is unused
```

Source, line 17 (untrusted):
```text
	nopGit
```

Files: `internal/executor/workspace/prepare_test.go`

</details>

