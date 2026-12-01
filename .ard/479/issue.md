---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/agentjob

Issue #479, filed by the `docs` scanner from `63cf48560bd5dbbe21400f2b4f7112d7da55c070`.

## Findings

<!-- ard:findings -->
- [ ] internal/agentjob: const block starting UntrustedHeader has no doc comment <!-- ard:fp=docs:undoc:internal/agentjob:UntrustedHeader sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/agentjob: const block starting UntrustedHeader has no doc comment</summary>

Undocumented exported const block `UntrustedHeader`.

- `internal/agentjob/snapshot.go:18`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/agentjob/snapshot.go`

</details>

