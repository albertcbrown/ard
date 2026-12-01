---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/effects

Issue #497, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/effects: DryRun.UpdatePR has no doc comment <!-- ard:fp=docs:undoc:internal/effects:DryRun.UpdatePR sev=low -->
- [ ] internal/effects: Live.AddLabels has no doc comment <!-- ard:fp=docs:undoc:internal/effects:Live.AddLabels sev=low -->
- [ ] internal/effects: Live.Commit has no doc comment <!-- ard:fp=docs:undoc:internal/effects:Live.Commit sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/effects: DryRun.UpdatePR has no doc comment</summary>

Undocumented exported method `DryRun.UpdatePR`.

- `internal/effects/dryrun.go:188`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/effects/dryrun.go`

</details>

<details><summary>internal/effects: Live.AddLabels has no doc comment</summary>

Undocumented exported method `Live.AddLabels`.

- `internal/effects/live.go:90`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/effects/live.go`

</details>

<details><summary>internal/effects: Live.Commit has no doc comment</summary>

Undocumented exported method `Live.Commit`.

- `internal/effects/live.go:167`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/effects/live.go`

</details>

