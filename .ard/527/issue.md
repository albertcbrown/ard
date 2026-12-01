---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/github/fake

Issue #527, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/github/fake: Fake.CreateIssue has no doc comment <!-- ard:fp=docs:undoc:internal/github/fake:Fake.CreateIssue sev=low -->
- [ ] internal/github/fake: Fake.CreateLabel has no doc comment <!-- ard:fp=docs:undoc:internal/github/fake:Fake.CreateLabel sev=low -->
- [ ] internal/github/fake: Fake.CreatePR has no doc comment <!-- ard:fp=docs:undoc:internal/github/fake:Fake.CreatePR sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/github/fake: Fake.CreateIssue has no doc comment</summary>

Undocumented exported method `Fake.CreateIssue`.

- `internal/github/fake/fake.go:819`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/fake/fake.go`

</details>

<details><summary>internal/github/fake: Fake.CreateLabel has no doc comment</summary>

Undocumented exported method `Fake.CreateLabel`.

- `internal/github/fake/fake.go:933`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/fake/fake.go`

</details>

<details><summary>internal/github/fake: Fake.CreatePR has no doc comment</summary>

Undocumented exported method `Fake.CreatePR`.

- `internal/github/fake/fake.go:996`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/fake/fake.go`

</details>

