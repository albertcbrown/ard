---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/scanner/stale

Issue #548, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/scanner/stale: Closer.Interval has no doc comment <!-- ard:fp=docs:undoc:internal/scanner/stale:Closer.Interval sev=low -->
- [ ] internal/scanner/stale: Closer.Name has no doc comment <!-- ard:fp=docs:undoc:internal/scanner/stale:Closer.Name sev=low -->
- [ ] internal/scanner/stale: Closer.Tick has no doc comment <!-- ard:fp=docs:undoc:internal/scanner/stale:Closer.Tick sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/scanner/stale: Closer.Interval has no doc comment</summary>

Undocumented exported method `Closer.Interval`.

- `internal/scanner/stale/stale.go:66`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/scanner/stale/stale.go`

</details>

<details><summary>internal/scanner/stale: Closer.Name has no doc comment</summary>

Undocumented exported method `Closer.Name`.

- `internal/scanner/stale/stale.go:65`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/scanner/stale/stale.go`

</details>

<details><summary>internal/scanner/stale: Closer.Tick has no doc comment</summary>

Undocumented exported method `Closer.Tick`.

- `internal/scanner/stale/stale.go:71`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/scanner/stale/stale.go`

</details>

