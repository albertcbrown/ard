---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/executor

Issue #504, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/executor: const block starting Combined has no doc comment <!-- ard:fp=docs:undoc:internal/executor:Combined sev=low -->
- [ ] internal/executor: var block starting ErrInvalidJob has no doc comment <!-- ard:fp=docs:undoc:internal/executor:ErrInvalidJob sev=low -->
- [ ] internal/executor: Job has no doc comment <!-- ard:fp=docs:undoc:internal/executor:Job sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/executor: const block starting Combined has no doc comment</summary>

Undocumented exported const block `Combined`.

- `internal/executor/executor.go:198`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/executor/executor.go`

</details>

<details><summary>internal/executor: var block starting ErrInvalidJob has no doc comment</summary>

Undocumented exported var block `ErrInvalidJob`.

- `internal/executor/errors.go:6`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/executor/errors.go`

</details>

<details><summary>internal/executor: Job has no doc comment</summary>

Undocumented exported type `Job`.

- `internal/executor/executor.go:39`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/executor/executor.go`

</details>

