---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/github/fake

Issue #531, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/github/fake: Fake.ListCheckRuns has no doc comment <!-- ard:fp=docs:undoc:internal/github/fake:Fake.ListCheckRuns sev=low -->
- [ ] internal/github/fake: Fake.ListComments has no doc comment <!-- ard:fp=docs:undoc:internal/github/fake:Fake.ListComments sev=low -->
- [ ] internal/github/fake: Fake.ListCommitStatuses has no doc comment <!-- ard:fp=docs:undoc:internal/github/fake:Fake.ListCommitStatuses sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/github/fake: Fake.ListCheckRuns has no doc comment</summary>

Undocumented exported method `Fake.ListCheckRuns`.

- `internal/github/fake/fake.go:743`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/fake/fake.go`

</details>

<details><summary>internal/github/fake: Fake.ListComments has no doc comment</summary>

Undocumented exported method `Fake.ListComments`.

- `internal/github/fake/fake.go:588`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/fake/fake.go`

</details>

<details><summary>internal/github/fake: Fake.ListCommitStatuses has no doc comment</summary>

Undocumented exported method `Fake.ListCommitStatuses`.

- `internal/github/fake/fake.go:752`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/fake/fake.go`

</details>

