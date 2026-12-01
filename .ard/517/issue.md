---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/github

Issue #517, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/github: HTTP.ListIssues has no doc comment <!-- ard:fp=docs:undoc:internal/github:HTTP.ListIssues sev=low -->
- [ ] internal/github: HTTP.ListLabels has no doc comment <!-- ard:fp=docs:undoc:internal/github:HTTP.ListLabels sev=low -->
- [ ] internal/github: HTTP.ListPRFiles has no doc comment <!-- ard:fp=docs:undoc:internal/github:HTTP.ListPRFiles sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/github: HTTP.ListIssues has no doc comment</summary>

Undocumented exported method `HTTP.ListIssues`.

- `internal/github/http.go:429`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/http.go`

</details>

<details><summary>internal/github: HTTP.ListLabels has no doc comment</summary>

Undocumented exported method `HTTP.ListLabels`.

- `internal/github/http.go:524`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/http.go`

</details>

<details><summary>internal/github: HTTP.ListPRFiles has no doc comment</summary>

Undocumented exported method `HTTP.ListPRFiles`.

- `internal/github/http.go:585`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/http.go`

</details>

