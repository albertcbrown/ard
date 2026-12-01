---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/effects

Issue #503, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/effects: Live.UpdateLabel has no doc comment <!-- ard:fp=docs:undoc:internal/effects:Live.UpdateLabel sev=low -->
- [ ] internal/effects: Live.UpdatePR has no doc comment <!-- ard:fp=docs:undoc:internal/effects:Live.UpdatePR sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/effects: Live.UpdateLabel has no doc comment</summary>

Undocumented exported method `Live.UpdateLabel`.

- `internal/effects/live.go:108`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/effects/live.go`

</details>

<details><summary>internal/effects: Live.UpdatePR has no doc comment</summary>

Undocumented exported method `Live.UpdatePR`.

- `internal/effects/live.go:125`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/effects/live.go`

</details>

