---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/github

Issue #525, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/github: TokenAuth.Kind has no doc comment <!-- ard:fp=docs:undoc:internal/github:TokenAuth.Kind sev=low -->
- [ ] internal/github: TokenAuth.Token has no doc comment <!-- ard:fp=docs:undoc:internal/github:TokenAuth.Token sev=low -->
- [ ] internal/github: TokenAuth.Transport has no doc comment <!-- ard:fp=docs:undoc:internal/github:TokenAuth.Transport sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/github: TokenAuth.Kind has no doc comment</summary>

Undocumented exported method `TokenAuth.Kind`.

- `internal/github/auth.go:234`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/auth.go`

</details>

<details><summary>internal/github: TokenAuth.Token has no doc comment</summary>

Undocumented exported method `TokenAuth.Token`.

- `internal/github/auth.go:251`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/auth.go`

</details>

<details><summary>internal/github: TokenAuth.Transport has no doc comment</summary>

Undocumented exported method `TokenAuth.Transport`.

- `internal/github/auth.go:236`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/auth.go`

</details>

