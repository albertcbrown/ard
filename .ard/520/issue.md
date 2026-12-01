---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/github

Issue #520, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/github: HTTP.MergePR has no doc comment <!-- ard:fp=docs:undoc:internal/github:HTTP.MergePR sev=low -->
- [ ] internal/github: HTTP.PinIssue has no doc comment <!-- ard:fp=docs:undoc:internal/github:HTTP.PinIssue sev=low -->
- [ ] internal/github: HTTP.RemoveLabel has no doc comment <!-- ard:fp=docs:undoc:internal/github:HTTP.RemoveLabel sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/github: HTTP.MergePR has no doc comment</summary>

Undocumented exported method `HTTP.MergePR`.

- `internal/github/http.go:989`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/http.go`

</details>

<details><summary>internal/github: HTTP.PinIssue has no doc comment</summary>

Undocumented exported method `HTTP.PinIssue`.

- `internal/github/http.go:878`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/http.go`

</details>

<details><summary>internal/github: HTTP.RemoveLabel has no doc comment</summary>

Undocumented exported method `HTTP.RemoveLabel`.

- `internal/github/http.go:894`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/http.go`

</details>

