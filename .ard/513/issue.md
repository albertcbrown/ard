---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/github

Issue #513, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/github: HTTP.CreateReview has no doc comment <!-- ard:fp=docs:undoc:internal/github:HTTP.CreateReview sev=low -->
- [ ] internal/github: HTTP.DeleteBranch has no doc comment <!-- ard:fp=docs:undoc:internal/github:HTTP.DeleteBranch sev=low -->
- [ ] internal/github: HTTP.GetApp has no doc comment <!-- ard:fp=docs:undoc:internal/github:HTTP.GetApp sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/github: HTTP.CreateReview has no doc comment</summary>

Undocumented exported method `HTTP.CreateReview`.

- `internal/github/http.go:951`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/http.go`

</details>

<details><summary>internal/github: HTTP.DeleteBranch has no doc comment</summary>

Undocumented exported method `HTTP.DeleteBranch`.

- `internal/github/http.go:1010`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/http.go`

</details>

<details><summary>internal/github: HTTP.GetApp has no doc comment</summary>

Undocumented exported method `HTTP.GetApp`.

- `internal/github/http.go:767`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/http.go`

</details>

