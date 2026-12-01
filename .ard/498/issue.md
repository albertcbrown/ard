---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/effects

Issue #498, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/effects: Live.CreateComment has no doc comment <!-- ard:fp=docs:undoc:internal/effects:Live.CreateComment sev=low -->
- [ ] internal/effects: Live.CreateIssue has no doc comment <!-- ard:fp=docs:undoc:internal/effects:Live.CreateIssue sev=low -->
- [ ] internal/effects: Live.CreateLabel has no doc comment <!-- ard:fp=docs:undoc:internal/effects:Live.CreateLabel sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/effects: Live.CreateComment has no doc comment</summary>

Undocumented exported method `Live.CreateComment`.

- `internal/effects/live.go:112`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/effects/live.go`

</details>

<details><summary>internal/effects: Live.CreateIssue has no doc comment</summary>

Undocumented exported method `Live.CreateIssue`.

- `internal/effects/live.go:66`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/effects/live.go`

</details>

<details><summary>internal/effects: Live.CreateLabel has no doc comment</summary>

Undocumented exported method `Live.CreateLabel`.

- `internal/effects/live.go:104`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/effects/live.go`

</details>

