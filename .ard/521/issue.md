---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/github

Issue #521, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/github: HTTP.RequiredChecks has no doc comment <!-- ard:fp=docs:undoc:internal/github:HTTP.RequiredChecks sev=low -->
- [ ] internal/github: HTTP.SearchIssues has no doc comment <!-- ard:fp=docs:undoc:internal/github:HTTP.SearchIssues sev=low -->
- [ ] internal/github: HTTP.UpdateBranch has no doc comment <!-- ard:fp=docs:undoc:internal/github:HTTP.UpdateBranch sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/github: HTTP.RequiredChecks has no doc comment</summary>

Undocumented exported method `HTTP.RequiredChecks`.

- `internal/github/http.go:651`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/http.go`

</details>

<details><summary>internal/github: HTTP.SearchIssues has no doc comment</summary>

Undocumented exported method `HTTP.SearchIssues`.

- `internal/github/http.go:457`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/http.go`

</details>

<details><summary>internal/github: HTTP.UpdateBranch has no doc comment</summary>

Undocumented exported method `HTTP.UpdateBranch`.

- `internal/github/http.go:975`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/http.go`

</details>

