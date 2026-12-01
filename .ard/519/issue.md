---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/github

Issue #519, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/github: HTTP.ListRulesets has no doc comment <!-- ard:fp=docs:undoc:internal/github:HTTP.ListRulesets sev=low -->
- [ ] internal/github: HTTP.ListTimeline has no doc comment <!-- ard:fp=docs:undoc:internal/github:HTTP.ListTimeline sev=low -->
- [ ] internal/github: HTTP.MarkReady has no doc comment <!-- ard:fp=docs:undoc:internal/github:HTTP.MarkReady sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/github: HTTP.ListRulesets has no doc comment</summary>

Undocumented exported method `HTTP.ListRulesets`.

- `internal/github/http.go:782`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/http.go`

</details>

<details><summary>internal/github: HTTP.ListTimeline has no doc comment</summary>

Undocumented exported method `HTTP.ListTimeline`.

- `internal/github/http.go:507`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/http.go`

</details>

<details><summary>internal/github: HTTP.MarkReady has no doc comment</summary>

Undocumented exported method `HTTP.MarkReady`.

- `internal/github/http.go:943`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/http.go`

</details>

