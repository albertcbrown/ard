---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/github

Issue #523, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/github: HTTPError.Error has no doc comment <!-- ard:fp=docs:undoc:internal/github:HTTPError.Error sev=low -->
- [ ] internal/github: RateLimitError.Error has no doc comment <!-- ard:fp=docs:undoc:internal/github:RateLimitError.Error sev=low -->
- [ ] internal/github: const block starting ReasonCompleted has no doc comment <!-- ard:fp=docs:undoc:internal/github:ReasonCompleted sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/github: HTTPError.Error has no doc comment</summary>

Undocumented exported method `HTTPError.Error`.

- `internal/github/errors.go:53`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/errors.go`

</details>

<details><summary>internal/github: RateLimitError.Error has no doc comment</summary>

Undocumented exported method `RateLimitError.Error`.

- `internal/github/errors.go:36`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/errors.go`

</details>

<details><summary>internal/github: const block starting ReasonCompleted has no doc comment</summary>

Undocumented exported const block `ReasonCompleted`.

- `internal/github/types.go:28`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/github/types.go`

</details>

