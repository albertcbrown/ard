---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/config

Issue #489, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/config: Error.Error has no doc comment <!-- ard:fp=docs:undoc:internal/config:Error.Error sev=low -->
- [ ] internal/config: Errors.Error has no doc comment <!-- ard:fp=docs:undoc:internal/config:Errors.Error sev=low -->
- [ ] internal/config: Errors.Unwrap has no doc comment <!-- ard:fp=docs:undoc:internal/config:Errors.Unwrap sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/config: Error.Error has no doc comment</summary>

Undocumented exported method `Error.Error`.

- `internal/config/errors.go:15`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/config/errors.go`

</details>

<details><summary>internal/config: Errors.Error has no doc comment</summary>

Undocumented exported method `Errors.Error`.

- `internal/config/errors.go:28`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/config/errors.go`

</details>

<details><summary>internal/config: Errors.Unwrap has no doc comment</summary>

Undocumented exported method `Errors.Unwrap`.

- `internal/config/errors.go:36`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/config/errors.go`

</details>

