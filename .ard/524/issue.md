---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/github

Issue #524, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/github: RepoMovedError.Error has no doc comment <!-- ard:fp=docs:undoc:internal/github:RepoMovedError.Error sev=low -->
- [ ] internal/github: RepoMovedError.Unwrap has no doc comment <!-- ard:fp=docs:undoc:internal/github:RepoMovedError.Unwrap sev=low -->
- [ ] internal/github: const block starting StateOpen has no doc comment <!-- ard:fp=docs:undoc:internal/github:StateOpen sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/github: RepoMovedError.Error has no doc comment</summary>

Undocumented exported method `RepoMovedError.Error`.

- `internal/github/errors.go:65`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/errors.go`

</details>

<details><summary>internal/github: RepoMovedError.Unwrap has no doc comment</summary>

Undocumented exported method `RepoMovedError.Unwrap`.

- `internal/github/errors.go:72`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/errors.go`

</details>

<details><summary>internal/github: const block starting StateOpen has no doc comment</summary>

Undocumented exported const block `StateOpen`.

- `internal/github/types.go:19`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/types.go`

</details>

