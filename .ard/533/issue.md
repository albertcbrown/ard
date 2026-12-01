---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/github/fake

Issue #533, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/github/fake: Fake.ListReviewComments has no doc comment <!-- ard:fp=docs:undoc:internal/github/fake:Fake.ListReviewComments sev=low -->
- [ ] internal/github/fake: Fake.ListReviews has no doc comment <!-- ard:fp=docs:undoc:internal/github/fake:Fake.ListReviews sev=low -->
- [ ] internal/github/fake: Fake.ListRulesets has no doc comment <!-- ard:fp=docs:undoc:internal/github/fake:Fake.ListRulesets sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/github/fake: Fake.ListReviewComments has no doc comment</summary>

Undocumented exported method `Fake.ListReviewComments`.

- `internal/github/fake/fake.go:701`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/fake/fake.go`

</details>

<details><summary>internal/github/fake: Fake.ListReviews has no doc comment</summary>

Undocumented exported method `Fake.ListReviews`.

- `internal/github/fake/fake.go:714`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/fake/fake.go`

</details>

<details><summary>internal/github/fake: Fake.ListRulesets has no doc comment</summary>

Undocumented exported method `Fake.ListRulesets`.

- `internal/github/fake/fake.go:789`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/fake/fake.go`

</details>

