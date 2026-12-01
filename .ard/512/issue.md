---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/github

Issue #512, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/github: HTTP.CreateIssue has no doc comment <!-- ard:fp=docs:undoc:internal/github:HTTP.CreateIssue sev=low -->
- [ ] internal/github: HTTP.CreateLabel has no doc comment <!-- ard:fp=docs:undoc:internal/github:HTTP.CreateLabel sev=low -->
- [ ] internal/github: HTTP.CreatePR has no doc comment <!-- ard:fp=docs:undoc:internal/github:HTTP.CreatePR sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/github: HTTP.CreateIssue has no doc comment</summary>

Undocumented exported method `HTTP.CreateIssue`.

- `internal/github/http.go:852`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/http.go`

</details>

<details><summary>internal/github: HTTP.CreateLabel has no doc comment</summary>

Undocumented exported method `HTTP.CreateLabel`.

- `internal/github/http.go:902`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/http.go`

</details>

<details><summary>internal/github: HTTP.CreatePR has no doc comment</summary>

Undocumented exported method `HTTP.CreatePR`.

- `internal/github/http.go:926`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/http.go`

</details>

