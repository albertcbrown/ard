---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/state

Issue #551, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/state: var block starting ErrNotFound has no doc comment <!-- ard:fp=docs:undoc:internal/state:ErrNotFound sev=low -->
- [ ] internal/state: const block starting StatusRunning has no doc comment <!-- ard:fp=docs:undoc:internal/state:StatusRunning sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/state: var block starting ErrNotFound has no doc comment</summary>

Undocumented exported var block `ErrNotFound`.

- `internal/state/store.go:30`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/state/store.go`

</details>

<details><summary>internal/state: const block starting StatusRunning has no doc comment</summary>

Undocumented exported const block `StatusRunning`.

- `internal/state/jobs.go:19`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/state/jobs.go`

</details>

