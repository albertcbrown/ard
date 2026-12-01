---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/effects

Issue #494, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/effects: DryRun.DeleteBranch has no doc comment <!-- ard:fp=docs:undoc:internal/effects:DryRun.DeleteBranch sev=low -->
- [ ] internal/effects: DryRun.DryRun has no doc comment <!-- ard:fp=docs:undoc:internal/effects:DryRun.DryRun sev=low -->
- [ ] internal/effects: DryRun.MarkReady has no doc comment <!-- ard:fp=docs:undoc:internal/effects:DryRun.MarkReady sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/effects: DryRun.DeleteBranch has no doc comment</summary>

Undocumented exported method `DryRun.DeleteBranch`.

- `internal/effects/dryrun.go:227`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/effects/dryrun.go`

</details>

<details><summary>internal/effects: DryRun.DryRun has no doc comment</summary>

Undocumented exported method `DryRun.DryRun`.

- `internal/effects/dryrun.go:67`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/effects/dryrun.go`

</details>

<details><summary>internal/effects: DryRun.MarkReady has no doc comment</summary>

Undocumented exported method `DryRun.MarkReady`.

- `internal/effects/dryrun.go:200`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/effects/dryrun.go`

</details>

