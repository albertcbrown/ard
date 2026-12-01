---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/gitx

Issue #539, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/gitx: LimitError.Error has no doc comment <!-- ard:fp=docs:undoc:internal/gitx:LimitError.Error sev=low -->
- [ ] internal/gitx: Version.String has no doc comment <!-- ard:fp=docs:undoc:internal/gitx:Version.String sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/gitx: LimitError.Error has no doc comment</summary>

Undocumented exported method `LimitError.Error`.

- `internal/gitx/snapshot.go:61`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/gitx/snapshot.go`

</details>

<details><summary>internal/gitx: Version.String has no doc comment</summary>

Undocumented exported method `Version.String`.

- `internal/gitx/version.go:18`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/gitx/version.go`

</details>

