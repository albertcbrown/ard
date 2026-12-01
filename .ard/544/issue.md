---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/redact

Issue #544, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/redact: const block starting DefaultMaxBytes has no doc comment <!-- ard:fp=docs:undoc:internal/redact:DefaultMaxBytes sev=low -->
- [ ] internal/redact: Gitleaks has no doc comment <!-- ard:fp=docs:undoc:internal/redact:Gitleaks sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/redact: const block starting DefaultMaxBytes has no doc comment</summary>

Undocumented exported const block `DefaultMaxBytes`.

- `internal/redact/redact.go:18`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/redact/redact.go`

</details>

<details><summary>internal/redact: Gitleaks has no doc comment</summary>

Undocumented exported function `Gitleaks`.

- `internal/redact/gitleaks.go:38`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/redact/gitleaks.go`

</details>

