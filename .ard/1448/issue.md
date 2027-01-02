---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/triage#4

Issue #1448, filed by the `docs` scanner from `93b0aafc1af9b9141f7f631a9ffdec2d6c289196`.

## Findings

<!-- ard:findings -->
- [ ] internal/triage: TestsError.Error has no doc comment <!-- ard:fp=docs:undoc:internal/triage:TestsError.Error sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/triage: TestsError.Error has no doc comment</summary>

Undocumented exported method `TestsError.Error`.

- `internal/triage/tests.go:34`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/triage/tests.go`

</details>

