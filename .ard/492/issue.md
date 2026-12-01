---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/effects

Issue #492, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/effects: DryRun.AddLabels has no doc comment <!-- ard:fp=docs:undoc:internal/effects:DryRun.AddLabels sev=low -->
- [ ] internal/effects: DryRun.CreateComment has no doc comment <!-- ard:fp=docs:undoc:internal/effects:DryRun.CreateComment sev=low -->
- [ ] internal/effects: DryRun.CreateIssue has no doc comment <!-- ard:fp=docs:undoc:internal/effects:DryRun.CreateIssue sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/effects: DryRun.AddLabels has no doc comment</summary>

Undocumented exported method `DryRun.AddLabels`.

- `internal/effects/dryrun.go:145`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/effects/dryrun.go`

</details>

<details><summary>internal/effects: DryRun.CreateComment has no doc comment</summary>

Undocumented exported method `DryRun.CreateComment`.

- `internal/effects/dryrun.go:165`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/effects/dryrun.go`

</details>

<details><summary>internal/effects: DryRun.CreateIssue has no doc comment</summary>

Undocumented exported method `DryRun.CreateIssue`.

- `internal/effects/dryrun.go:105`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/effects/dryrun.go`

</details>

