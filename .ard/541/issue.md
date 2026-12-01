---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/intake

Issue #541, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/intake: const block starting OutcomeAdmit has no doc comment <!-- ard:fp=docs:undoc:internal/intake:OutcomeAdmit sev=low -->
- [ ] internal/intake: const block starting ReasonAllMode has no doc comment <!-- ard:fp=docs:undoc:internal/intake:ReasonAllMode sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/intake: const block starting OutcomeAdmit has no doc comment</summary>

Undocumented exported const block `OutcomeAdmit`.

- `internal/intake/intake.go:47`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/intake/intake.go`

</details>

<details><summary>internal/intake: const block starting ReasonAllMode has no doc comment</summary>

Undocumented exported const block `ReasonAllMode`.

- `internal/intake/intake.go:55`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/intake/intake.go`

</details>

