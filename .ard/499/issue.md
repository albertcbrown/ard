---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/effects

Issue #499, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/effects: Live.CreatePR has no doc comment <!-- ard:fp=docs:undoc:internal/effects:Live.CreatePR sev=low -->
- [ ] internal/effects: Live.CreateReview has no doc comment <!-- ard:fp=docs:undoc:internal/effects:Live.CreateReview sev=low -->
- [ ] internal/effects: Live.DeleteBranch has no doc comment <!-- ard:fp=docs:undoc:internal/effects:Live.DeleteBranch sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/effects: Live.CreatePR has no doc comment</summary>

Undocumented exported method `Live.CreatePR`.

- `internal/effects/live.go:120`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/effects/live.go`

</details>

<details><summary>internal/effects: Live.CreateReview has no doc comment</summary>

Undocumented exported method `Live.CreateReview`.

- `internal/effects/live.go:139`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/effects/live.go`

</details>

<details><summary>internal/effects: Live.DeleteBranch has no doc comment</summary>

Undocumented exported method `Live.DeleteBranch`.

- `internal/effects/live.go:163`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/effects/live.go`

</details>

