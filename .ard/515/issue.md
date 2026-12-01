---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/github

Issue #515, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/github: HTTP.GetPermission has no doc comment <!-- ard:fp=docs:undoc:internal/github:HTTP.GetPermission sev=low -->
- [ ] internal/github: HTTP.GetVariable has no doc comment <!-- ard:fp=docs:undoc:internal/github:HTTP.GetVariable sev=low -->
- [ ] internal/github: HTTP.Identity has no doc comment <!-- ard:fp=docs:undoc:internal/github:HTTP.Identity sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/github: HTTP.GetPermission has no doc comment</summary>

Undocumented exported method `HTTP.GetPermission`.

- `internal/github/http.go:541`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/http.go`

</details>

<details><summary>internal/github: HTTP.GetVariable has no doc comment</summary>

Undocumented exported method `HTTP.GetVariable`.

- `internal/github/http.go:838`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/http.go`

</details>

<details><summary>internal/github: HTTP.Identity has no doc comment</summary>

Undocumented exported method `HTTP.Identity`.

- `internal/github/http.go:372`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/http.go`

</details>

