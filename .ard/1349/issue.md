---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/executor#0

Issue #1349, filed by the `docs` scanner from `221d7a68e5b29397873930ad00c1cb8246bc928c`.

## Findings

<!-- ard:findings -->
- [ ] internal/executor: DockerUnavailableError.Error has no doc comment <!-- ard:fp=docs:undoc:internal/executor:DockerUnavailableError.Error sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/executor: DockerUnavailableError.Error has no doc comment</summary>

Undocumented exported method `DockerUnavailableError.Error`.

- `internal/executor/errors.go:39`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/executor/errors.go`

</details>

