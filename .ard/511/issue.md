---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/github

Issue #511, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/github: HTTP.AddLabels has no doc comment <!-- ard:fp=docs:undoc:internal/github:HTTP.AddLabels sev=low -->
- [ ] internal/github: HTTP.AppID has no doc comment <!-- ard:fp=docs:undoc:internal/github:HTTP.AppID sev=low -->
- [ ] internal/github: HTTP.CreateComment has no doc comment <!-- ard:fp=docs:undoc:internal/github:HTTP.CreateComment sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/github: HTTP.AddLabels has no doc comment</summary>

Undocumented exported method `HTTP.AddLabels`.

- `internal/github/http.go:886`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/http.go`

</details>

<details><summary>internal/github: HTTP.AppID has no doc comment</summary>

Undocumented exported method `HTTP.AppID`.

- `internal/github/http.go:762`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/http.go`

</details>

<details><summary>internal/github: HTTP.CreateComment has no doc comment</summary>

Undocumented exported method `HTTP.CreateComment`.

- `internal/github/http.go:918`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/http.go`

</details>

