---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/setupcmd

Issue #550, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/setupcmd: Conversion.GoString has no doc comment <!-- ard:fp=docs:undoc:internal/setupcmd:Conversion.GoString sev=low -->
- [ ] internal/setupcmd: Conversion.String has no doc comment <!-- ard:fp=docs:undoc:internal/setupcmd:Conversion.String sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/setupcmd: Conversion.GoString has no doc comment</summary>

Undocumented exported method `Conversion.GoString`.

- `internal/setupcmd/convert.go:26`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/setupcmd/convert.go`

</details>

<details><summary>internal/setupcmd: Conversion.String has no doc comment</summary>

Undocumented exported method `Conversion.String`.

- `internal/setupcmd/convert.go:23`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/setupcmd/convert.go`

</details>

