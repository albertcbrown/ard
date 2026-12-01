---
role: docs
status: done
attempt: 1
---
# docs: findings in internal/executor/kube/api/fake

Issue #507, filed by the `docs` scanner from `3b90362f66be95b18a43fd6a845214b3f154fd17`.

## Findings

<!-- ard:findings -->
- [ ] internal/executor/kube/api/fake: Fake.CreatePod has no doc comment <!-- ard:fp=docs:undoc:internal/executor/kube/api/fake:Fake.CreatePod sev=low -->
- [ ] internal/executor/kube/api/fake: Fake.CreateSecret has no doc comment <!-- ard:fp=docs:undoc:internal/executor/kube/api/fake:Fake.CreateSecret sev=low -->
- [ ] internal/executor/kube/api/fake: Fake.DeletePod has no doc comment <!-- ard:fp=docs:undoc:internal/executor/kube/api/fake:Fake.DeletePod sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/executor/kube/api/fake: Fake.CreatePod has no doc comment</summary>

Undocumented exported method `Fake.CreatePod`.

- `internal/executor/kube/api/fake/fake.go:77`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/executor/kube/api/fake/fake.go`

</details>

<details><summary>internal/executor/kube/api/fake: Fake.CreateSecret has no doc comment</summary>

Undocumented exported method `Fake.CreateSecret`.

- `internal/executor/kube/api/fake/fake.go:163`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/executor/kube/api/fake/fake.go`

</details>

<details><summary>internal/executor/kube/api/fake: Fake.DeletePod has no doc comment</summary>

Undocumented exported method `Fake.DeletePod`.

- `internal/executor/kube/api/fake/fake.go:153`

Add a comment directly above the declaration that starts with its name (https://go.dev/doc/comment); for a const/var block, a comment on the block documents every name in it.

Files: `internal/executor/kube/api/fake/fake.go`

</details>

