---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/effects

Issue #502, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/effects: Live.UpdateBranch has no doc comment <!-- ard:fp=docs:undoc:internal/effects:Live.UpdateBranch sev=low -->
- [ ] internal/effects: Live.UpdateIssue has no doc comment <!-- ard:fp=docs:undoc:internal/effects:Live.UpdateIssue sev=low -->
- [ ] internal/effects: Live.UpdateIssueBody has no doc comment <!-- ard:fp=docs:undoc:internal/effects:Live.UpdateIssueBody sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/effects: Live.UpdateBranch has no doc comment</summary>

Undocumented exported method `Live.UpdateBranch`.

- `internal/effects/live.go:148`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/effects/live.go`

</details>

<details><summary>internal/effects: Live.UpdateIssue has no doc comment</summary>

Undocumented exported method `Live.UpdateIssue`.

- `internal/effects/live.go:71`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/effects/live.go`

</details>

<details><summary>internal/effects: Live.UpdateIssueBody has no doc comment</summary>

Undocumented exported method `Live.UpdateIssueBody`.

- `internal/effects/live.go:79`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/effects/live.go`

</details>

