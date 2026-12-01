---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/scanner

Issue #545, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/scanner: DecodeError.Error has no doc comment <!-- ard:fp=docs:undoc:internal/scanner:DecodeError.Error sev=low -->
- [ ] internal/scanner: DecodeErrors.Error has no doc comment <!-- ard:fp=docs:undoc:internal/scanner:DecodeErrors.Error sev=low -->
- [ ] internal/scanner: Loop.Claims has no doc comment <!-- ard:fp=docs:undoc:internal/scanner:Loop.Claims sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/scanner: DecodeError.Error has no doc comment</summary>

Undocumented exported method `DecodeError.Error`.

- `internal/scanner/finding.go:76`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/scanner/finding.go`

</details>

<details><summary>internal/scanner: DecodeErrors.Error has no doc comment</summary>

Undocumented exported method `DecodeErrors.Error`.

- `internal/scanner/finding.go:81`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/scanner/finding.go`

</details>

<details><summary>internal/scanner: Loop.Claims has no doc comment</summary>

Undocumented exported method `Loop.Claims`.

- `internal/scanner/loop.go:54`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/scanner/loop.go`

</details>

