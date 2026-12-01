---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/github/fake

Issue #528, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/github/fake: Fake.CreateReview has no doc comment <!-- ard:fp=docs:undoc:internal/github/fake:Fake.CreateReview sev=low -->
- [ ] internal/github/fake: Fake.DeleteBranch has no doc comment <!-- ard:fp=docs:undoc:internal/github/fake:Fake.DeleteBranch sev=low -->
- [ ] internal/github/fake: Fake.GetApp has no doc comment <!-- ard:fp=docs:undoc:internal/github/fake:Fake.GetApp sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/github/fake: Fake.CreateReview has no doc comment</summary>

Undocumented exported method `Fake.CreateReview`.

- `internal/github/fake/fake.go:1055`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/fake/fake.go`

</details>

<details><summary>internal/github/fake: Fake.DeleteBranch has no doc comment</summary>

Undocumented exported method `Fake.DeleteBranch`.

- `internal/github/fake/fake.go:1153`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/fake/fake.go`

</details>

<details><summary>internal/github/fake: Fake.GetApp has no doc comment</summary>

Undocumented exported method `Fake.GetApp`.

- `internal/github/fake/fake.go:774`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/fake/fake.go`

</details>

