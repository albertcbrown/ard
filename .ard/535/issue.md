---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/github/fake

Issue #535, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/github/fake: Fake.PinIssue has no doc comment <!-- ard:fp=docs:undoc:internal/github/fake:Fake.PinIssue sev=low -->
- [ ] internal/github/fake: Fake.RemoveLabel has no doc comment <!-- ard:fp=docs:undoc:internal/github/fake:Fake.RemoveLabel sev=low -->
- [ ] internal/github/fake: Fake.SearchIssues has no doc comment <!-- ard:fp=docs:undoc:internal/github/fake:Fake.SearchIssues sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/github/fake: Fake.PinIssue has no doc comment</summary>

Undocumented exported method `Fake.PinIssue`.

- `internal/github/fake/fake.go:879`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/fake/fake.go`

</details>

<details><summary>internal/github/fake: Fake.RemoveLabel has no doc comment</summary>

Undocumented exported method `Fake.RemoveLabel`.

- `internal/github/fake/fake.go:913`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/fake/fake.go`

</details>

<details><summary>internal/github/fake: Fake.SearchIssues has no doc comment</summary>

Undocumented exported method `Fake.SearchIssues`.

- `internal/github/fake/fake.go:544`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/fake/fake.go`

</details>

