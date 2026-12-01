---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/prgate

Issue #543, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/prgate: CheckState.String has no doc comment <!-- ard:fp=docs:undoc:internal/prgate:CheckState.String sev=low -->
- [ ] internal/prgate: const block starting ChecksGreen has no doc comment <!-- ard:fp=docs:undoc:internal/prgate:ChecksGreen sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/prgate: CheckState.String has no doc comment</summary>

Undocumented exported method `CheckState.String`.

- `internal/prgate/checks.go:21`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/prgate/checks.go`

</details>

<details><summary>internal/prgate: const block starting ChecksGreen has no doc comment</summary>

Undocumented exported const block `ChecksGreen`.

- `internal/prgate/checks.go:16`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/prgate/checks.go`

</details>

