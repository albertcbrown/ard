---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/janitor

Issue #542, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/janitor: Janitor.Interval has no doc comment <!-- ard:fp=docs:undoc:internal/janitor:Janitor.Interval sev=low -->
- [ ] internal/janitor: Janitor.Name has no doc comment <!-- ard:fp=docs:undoc:internal/janitor:Janitor.Name sev=low -->
- [ ] internal/janitor: const block starting Name has no doc comment <!-- ard:fp=docs:undoc:internal/janitor:Name sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/janitor: Janitor.Interval has no doc comment</summary>

Undocumented exported method `Janitor.Interval`.

- `internal/janitor/janitor.go:72`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/janitor/janitor.go`

</details>

<details><summary>internal/janitor: Janitor.Name has no doc comment</summary>

Undocumented exported method `Janitor.Name`.

- `internal/janitor/janitor.go:71`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/janitor/janitor.go`

</details>

<details><summary>internal/janitor: const block starting Name has no doc comment</summary>

Undocumented exported const block `Name`.

- `internal/janitor/janitor.go:27`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/janitor/janitor.go`

</details>

