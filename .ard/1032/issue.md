---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/keymap#0

Issue #1032, filed by the `docs` scanner from `302e09ded9cd76e757e05d02b04590164b360c72`.

## Findings

<!-- ard:findings -->
- [ ] internal/keymap: package keymap has no package comment <!-- ard:fp=docs:pkg:internal/keymap sev=low -->
- [ ] internal/keymap: const block starting ScreenGlobal has no doc comment <!-- ard:fp=docs:undoc:internal/keymap:ScreenGlobal sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/keymap: package keymap has no package comment</summary>

Package without a package comment.

- `internal/keymap/keymap.go:1`

Add a comment directly above the package clause that starts with "Package keymap" (https://go.dev/doc/comment).

Files: `internal/keymap/keymap.go`

</details>

<details><summary>internal/keymap: const block starting ScreenGlobal has no doc comment</summary>

Undocumented exported const block `ScreenGlobal`.

- `internal/keymap/keymap.go:14`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/keymap/keymap.go`

</details>

