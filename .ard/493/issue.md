---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/effects

Issue #493, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/effects: DryRun.CreateLabel has no doc comment <!-- ard:fp=docs:undoc:internal/effects:DryRun.CreateLabel sev=low -->
- [ ] internal/effects: DryRun.CreatePR has no doc comment <!-- ard:fp=docs:undoc:internal/effects:DryRun.CreatePR sev=low -->
- [ ] internal/effects: DryRun.CreateReview has no doc comment <!-- ard:fp=docs:undoc:internal/effects:DryRun.CreateReview sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/effects: DryRun.CreateLabel has no doc comment</summary>

Undocumented exported method `DryRun.CreateLabel`.

- `internal/effects/dryrun.go:155`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/effects/dryrun.go`

</details>

<details><summary>internal/effects: DryRun.CreatePR has no doc comment</summary>

Undocumented exported method `DryRun.CreatePR`.

- `internal/effects/dryrun.go:175`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/effects/dryrun.go`

</details>

<details><summary>internal/effects: DryRun.CreateReview has no doc comment</summary>

Undocumented exported method `DryRun.CreateReview`.

- `internal/effects/dryrun.go:205`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/effects/dryrun.go`

</details>

