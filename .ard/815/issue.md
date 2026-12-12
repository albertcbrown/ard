---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/hoststat#1

Issue #815, filed by the `docs` scanner from `a22fa6816def8379b7262627a4d81b3ea2a67ad4`.

## Findings

<!-- ard:findings -->
- [ ] internal/hoststat: const block starting LevelOK has no doc comment <!-- ard:fp=docs:undoc:internal/hoststat:LevelOK sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/hoststat: const block starting LevelOK has no doc comment</summary>

Undocumented exported const block `LevelOK`.

- `internal/hoststat/types.go:11`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/hoststat/types.go`

</details>

