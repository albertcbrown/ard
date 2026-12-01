---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/github/fake

Issue #536, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/github/fake: Fake.UpdateBranch has no doc comment <!-- ard:fp=docs:undoc:internal/github/fake:Fake.UpdateBranch sev=low -->
- [ ] internal/github/fake: Fake.UpdateIssue has no doc comment <!-- ard:fp=docs:undoc:internal/github/fake:Fake.UpdateIssue sev=low -->
- [ ] internal/github/fake: Fake.UpdateLabel has no doc comment <!-- ard:fp=docs:undoc:internal/github/fake:Fake.UpdateLabel sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/github/fake: Fake.UpdateBranch has no doc comment</summary>

Undocumented exported method `Fake.UpdateBranch`.

- `internal/github/fake/fake.go:1080`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/fake/fake.go`

</details>

<details><summary>internal/github/fake: Fake.UpdateIssue has no doc comment</summary>

Undocumented exported method `Fake.UpdateIssue`.

- `internal/github/fake/fake.go:835`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/fake/fake.go`

</details>

<details><summary>internal/github/fake: Fake.UpdateLabel has no doc comment</summary>

Undocumented exported method `Fake.UpdateLabel`.

- `internal/github/fake/fake.go:949`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/fake/fake.go`

</details>

