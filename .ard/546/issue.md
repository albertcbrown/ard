---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/scanner

Issue #546, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/scanner: Loop.Interval has no doc comment <!-- ard:fp=docs:undoc:internal/scanner:Loop.Interval sev=low -->
- [ ] internal/scanner: Loop.Name has no doc comment <!-- ard:fp=docs:undoc:internal/scanner:Loop.Name sev=low -->
- [ ] internal/scanner: ScanError.Error has no doc comment <!-- ard:fp=docs:undoc:internal/scanner:ScanError.Error sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/scanner: Loop.Interval has no doc comment</summary>

Undocumented exported method `Loop.Interval`.

- `internal/scanner/loop.go:55`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/scanner/loop.go`

</details>

<details><summary>internal/scanner: Loop.Name has no doc comment</summary>

Undocumented exported method `Loop.Name`.

- `internal/scanner/loop.go:53`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/scanner/loop.go`

</details>

<details><summary>internal/scanner: ScanError.Error has no doc comment</summary>

Undocumented exported method `ScanError.Error`.

- `internal/scanner/store.go:103`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/scanner/store.go`

</details>

