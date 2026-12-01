---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/github

Issue #518, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/github: HTTP.ListPRs has no doc comment <!-- ard:fp=docs:undoc:internal/github:HTTP.ListPRs sev=low -->
- [ ] internal/github: HTTP.ListReviewComments has no doc comment <!-- ard:fp=docs:undoc:internal/github:HTTP.ListReviewComments sev=low -->
- [ ] internal/github: HTTP.ListReviews has no doc comment <!-- ard:fp=docs:undoc:internal/github:HTTP.ListReviews sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/github: HTTP.ListPRs has no doc comment</summary>

Undocumented exported method `HTTP.ListPRs`.

- `internal/github/http.go:560`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/http.go`

</details>

<details><summary>internal/github: HTTP.ListReviewComments has no doc comment</summary>

Undocumented exported method `HTTP.ListReviewComments`.

- `internal/github/http.go:602`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/http.go`

</details>

<details><summary>internal/github: HTTP.ListReviews has no doc comment</summary>

Undocumented exported method `HTTP.ListReviews`.

- `internal/github/http.go:620`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/http.go`

</details>

