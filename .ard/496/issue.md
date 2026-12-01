---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/effects

Issue #496, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/effects: DryRun.UpdateIssue has no doc comment <!-- ard:fp=docs:undoc:internal/effects:DryRun.UpdateIssue sev=low -->
- [ ] internal/effects: DryRun.UpdateIssueBody has no doc comment <!-- ard:fp=docs:undoc:internal/effects:DryRun.UpdateIssueBody sev=low -->
- [ ] internal/effects: DryRun.UpdateLabel has no doc comment <!-- ard:fp=docs:undoc:internal/effects:DryRun.UpdateLabel sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/effects: DryRun.UpdateIssue has no doc comment</summary>

Undocumented exported method `DryRun.UpdateIssue`.

- `internal/effects/dryrun.go:118`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/effects/dryrun.go`

</details>

<details><summary>internal/effects: DryRun.UpdateIssueBody has no doc comment</summary>

Undocumented exported method `DryRun.UpdateIssueBody`.

- `internal/effects/dryrun.go:136`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/effects/dryrun.go`

</details>

<details><summary>internal/effects: DryRun.UpdateLabel has no doc comment</summary>

Undocumented exported method `DryRun.UpdateLabel`.

- `internal/effects/dryrun.go:160`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/effects/dryrun.go`

</details>

