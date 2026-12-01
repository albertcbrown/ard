---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/github

Issue #510, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/github: AppAuth.Kind has no doc comment <!-- ard:fp=docs:undoc:internal/github:AppAuth.Kind sev=low -->
- [ ] internal/github: const block starting AuthApp has no doc comment <!-- ard:fp=docs:undoc:internal/github:AuthApp sev=low -->
- [ ] internal/github: ConnectError.Error has no doc comment <!-- ard:fp=docs:undoc:internal/github:ConnectError.Error sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/github: AppAuth.Kind has no doc comment</summary>

Undocumented exported method `AppAuth.Kind`.

- `internal/github/auth.go:65`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/auth.go`

</details>

<details><summary>internal/github: const block starting AuthApp has no doc comment</summary>

Undocumented exported const block `AuthApp`.

- `internal/github/types.go:172`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/types.go`

</details>

<details><summary>internal/github: ConnectError.Error has no doc comment</summary>

Undocumented exported method `ConnectError.Error`.

- `internal/github/errors.go:161`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/errors.go`

</details>

