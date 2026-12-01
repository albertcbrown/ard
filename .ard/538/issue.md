---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/github/query

Issue #538, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/github/query: const block starting TypeAny has no doc comment <!-- ard:fp=docs:undoc:internal/github/query:TypeAny sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/github/query: const block starting TypeAny has no doc comment</summary>

Undocumented exported const block `TypeAny`.

- `internal/github/query/query.go:15`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/query/query.go`

</details>

