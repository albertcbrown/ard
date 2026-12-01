---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/github/fake

Issue #530, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/github/fake: Fake.GetPermission has no doc comment <!-- ard:fp=docs:undoc:internal/github/fake:Fake.GetPermission sev=low -->
- [ ] internal/github/fake: Fake.GetVariable has no doc comment <!-- ard:fp=docs:undoc:internal/github/fake:Fake.GetVariable sev=low -->
- [ ] internal/github/fake: Fake.Identity has no doc comment <!-- ard:fp=docs:undoc:internal/github/fake:Fake.Identity sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/github/fake: Fake.GetPermission has no doc comment</summary>

Undocumented exported method `Fake.GetPermission`.

- `internal/github/fake/fake.go:635`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/fake/fake.go`

</details>

<details><summary>internal/github/fake: Fake.GetVariable has no doc comment</summary>

Undocumented exported method `Fake.GetVariable`.

- `internal/github/fake/fake.go:807`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/fake/fake.go`

</details>

<details><summary>internal/github/fake: Fake.Identity has no doc comment</summary>

Undocumented exported method `Fake.Identity`.

- `internal/github/fake/fake.go:481`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/fake/fake.go`

</details>

