---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/tarball

Issue #553, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/tarball: Error.Error has no doc comment <!-- ard:fp=docs:undoc:internal/tarball:Error.Error sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/tarball: Error.Error has no doc comment</summary>

Undocumented exported method `Error.Error`.

- `internal/tarball/errors.go:21`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/tarball/errors.go`

</details>

