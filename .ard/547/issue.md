---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/scanner

Issue #547, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/scanner: ScanError.Unwrap has no doc comment <!-- ard:fp=docs:undoc:internal/scanner:ScanError.Unwrap sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/scanner: ScanError.Unwrap has no doc comment</summary>

Undocumented exported method `ScanError.Unwrap`.

- `internal/scanner/store.go:115`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/scanner/store.go`

</details>

