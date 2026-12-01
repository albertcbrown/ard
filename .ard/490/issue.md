---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/config

Issue #490, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/config: const block starting KindScanner has no doc comment <!-- ard:fp=docs:undoc:internal/config:KindScanner sev=low -->
- [ ] internal/config: const block starting RoutePending has no doc comment <!-- ard:fp=docs:undoc:internal/config:RoutePending sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/config: const block starting KindScanner has no doc comment</summary>

Undocumented exported const block `KindScanner`.

- `internal/config/types.go:20`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/config/types.go`

</details>

<details><summary>internal/config: const block starting RoutePending has no doc comment</summary>

Undocumented exported const block `RoutePending`.

- `internal/config/types.go:86`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/config/types.go`

</details>

