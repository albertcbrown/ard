---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/github/fake

Issue #529, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/github/fake: Fake.GetIssue has no doc comment <!-- ard:fp=docs:undoc:internal/github/fake:Fake.GetIssue sev=low -->
- [ ] internal/github/fake: Fake.GetMergeSettings has no doc comment <!-- ard:fp=docs:undoc:internal/github/fake:Fake.GetMergeSettings sev=low -->
- [ ] internal/github/fake: Fake.GetPR has no doc comment <!-- ard:fp=docs:undoc:internal/github/fake:Fake.GetPR sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/github/fake: Fake.GetIssue has no doc comment</summary>

Undocumented exported method `Fake.GetIssue`.

- `internal/github/fake/fake.go:490`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/fake/fake.go`

</details>

<details><summary>internal/github/fake: Fake.GetMergeSettings has no doc comment</summary>

Undocumented exported method `Fake.GetMergeSettings`.

- `internal/github/fake/fake.go:798`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/fake/fake.go`

</details>

<details><summary>internal/github/fake: Fake.GetPR has no doc comment</summary>

Undocumented exported method `Fake.GetPR`.

- `internal/github/fake/fake.go:647`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/fake/fake.go`

</details>

