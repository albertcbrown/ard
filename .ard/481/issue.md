---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/closeout

Issue #481, filed by the `docs` scanner from `63cf48560bd5dbbe21400f2b4f7112d7da55c070`.

## Findings

<!-- ard:findings -->
- [ ] internal/closeout: NextReq.String has no doc comment <!-- ard:fp=docs:undoc:internal/closeout:NextReq.String sev=low -->
- [ ] internal/closeout: const block starting OutcomeDone has no doc comment <!-- ard:fp=docs:undoc:internal/closeout:OutcomeDone sev=low -->
- [ ] internal/closeout: const block starting PhasePrepared has no doc comment <!-- ard:fp=docs:undoc:internal/closeout:PhasePrepared sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/closeout: NextReq.String has no doc comment</summary>

Undocumented exported method `NextReq.String`.

- `internal/closeout/next.go:18`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/closeout/next.go`

</details>

<details><summary>internal/closeout: const block starting OutcomeDone has no doc comment</summary>

Undocumented exported const block `OutcomeDone`.

- `internal/closeout/plan.go:14`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/closeout/plan.go`

</details>

<details><summary>internal/closeout: const block starting PhasePrepared has no doc comment</summary>

Undocumented exported const block `PhasePrepared`.

- `internal/closeout/closeout.go:153`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/closeout/closeout.go`

</details>

