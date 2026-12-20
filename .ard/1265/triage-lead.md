---
role: lead
status: blocked
attempt: 1
---
This is a clear change: a command center notice when starter roles drift, plus a remappable key that opens the ard-init upgrade PR through the existing committer.Init path. It cannot start yet because it uses the drift result from issue #1264, and that work has not landed: the repository has no drift detection code yet (nothing defines the drift result or `binary_older`).

## Routing
None until the dependency lands. Once #1264 is merged, route to triage:engineer and worker engineer. This is Go code across the dashboard, keymap, committer and effect layer, plus tests and docs/proposal.md. triage:engineer is the only triage role this repository defines.

## Open issues
- Waits for #1264 (starter drift detection) to merge, because the notice, the confirm dialog and the PR body all read its result.
- Fits CLAUDE.md invariant 3 and PRODUCT.md, Non-goals: the change only proposes role-file updates through the ard-init branch and a PR a human merges. It never writes main or the local tree from ard serve.
