---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/github/fake

Issue #534, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/github/fake: Fake.ListTimeline has no doc comment <!-- ard:fp=docs:undoc:internal/github/fake:Fake.ListTimeline sev=low -->
- [ ] internal/github/fake: Fake.MarkReady has no doc comment <!-- ard:fp=docs:undoc:internal/github/fake:Fake.MarkReady sev=low -->
- [ ] internal/github/fake: Fake.MergePR has no doc comment <!-- ard:fp=docs:undoc:internal/github/fake:Fake.MergePR sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/github/fake: Fake.ListTimeline has no doc comment</summary>

Undocumented exported method `Fake.ListTimeline`.

- `internal/github/fake/fake.go:608`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/fake/fake.go`

</details>

<details><summary>internal/github/fake: Fake.MarkReady has no doc comment</summary>

Undocumented exported method `Fake.MarkReady`.

- `internal/github/fake/fake.go:1037`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/fake/fake.go`

</details>

<details><summary>internal/github/fake: Fake.MergePR has no doc comment</summary>

Undocumented exported method `Fake.MergePR`.

- `internal/github/fake/fake.go:1101`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/fake/fake.go`

</details>

