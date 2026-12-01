---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/imagescan

Issue #540, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/imagescan: Finding.String has no doc comment <!-- ard:fp=docs:undoc:internal/imagescan:Finding.String sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/imagescan: Finding.String has no doc comment</summary>

Undocumented exported method `Finding.String`.

- `internal/imagescan/imagescan.go:32`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/imagescan/imagescan.go`

</details>

