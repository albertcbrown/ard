---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/github

Issue #516, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/github: HTTP.ListCheckRuns has no doc comment <!-- ard:fp=docs:undoc:internal/github:HTTP.ListCheckRuns sev=low -->
- [ ] internal/github: HTTP.ListComments has no doc comment <!-- ard:fp=docs:undoc:internal/github:HTTP.ListComments sev=low -->
- [ ] internal/github: HTTP.ListCommitStatuses has no doc comment <!-- ard:fp=docs:undoc:internal/github:HTTP.ListCommitStatuses sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/github: HTTP.ListCheckRuns has no doc comment</summary>

Undocumented exported method `HTTP.ListCheckRuns`.

- `internal/github/http.go:703`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/http.go`

</details>

<details><summary>internal/github: HTTP.ListComments has no doc comment</summary>

Undocumented exported method `HTTP.ListComments`.

- `internal/github/http.go:486`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/http.go`

</details>

<details><summary>internal/github: HTTP.ListCommitStatuses has no doc comment</summary>

Undocumented exported method `HTTP.ListCommitStatuses`.

- `internal/github/http.go:720`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/http.go`

</details>

