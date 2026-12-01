---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/effects

Issue #495, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/effects: DryRun.PinIssue has no doc comment <!-- ard:fp=docs:undoc:internal/effects:DryRun.PinIssue sev=low -->
- [ ] internal/effects: DryRun.RemoveLabel has no doc comment <!-- ard:fp=docs:undoc:internal/effects:DryRun.RemoveLabel sev=low -->
- [ ] internal/effects: DryRun.UpdateBranch has no doc comment <!-- ard:fp=docs:undoc:internal/effects:DryRun.UpdateBranch sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/effects: DryRun.PinIssue has no doc comment</summary>

Undocumented exported method `DryRun.PinIssue`.

- `internal/effects/dryrun.go:140`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/effects/dryrun.go`

</details>

<details><summary>internal/effects: DryRun.RemoveLabel has no doc comment</summary>

Undocumented exported method `DryRun.RemoveLabel`.

- `internal/effects/dryrun.go:150`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/effects/dryrun.go`

</details>

<details><summary>internal/effects: DryRun.UpdateBranch has no doc comment</summary>

Undocumented exported method `DryRun.UpdateBranch`.

- `internal/effects/dryrun.go:216`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/effects/dryrun.go`

</details>

