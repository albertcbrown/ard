---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/cli

Issue #480, filed by the `docs` scanner from `63cf48560bd5dbbe21400f2b4f7112d7da55c070`.

## Findings

<!-- ard:findings -->
- [ ] internal/cli: ExitError.Error has no doc comment <!-- ard:fp=docs:undoc:internal/cli:ExitError.Error sev=low -->
- [ ] internal/cli: ExitError.Unwrap has no doc comment <!-- ard:fp=docs:undoc:internal/cli:ExitError.Unwrap sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/cli: ExitError.Error has no doc comment</summary>

Undocumented exported method `ExitError.Error`.

- `internal/cli/app.go:134`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/cli/app.go`

</details>

<details><summary>internal/cli: ExitError.Unwrap has no doc comment</summary>

Undocumented exported method `ExitError.Unwrap`.

- `internal/cli/app.go:135`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/cli/app.go`

</details>

