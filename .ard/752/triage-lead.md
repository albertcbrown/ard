---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Adds a command-center key that retries a failed job. After the user confirms, the controller removes the executor-failed label through the effect layer, using the same path as the existing hold and needs-human toggles. The change stays in the UI package, the controller's label action and docs/proposal.md, so only the engineer plans it.

## Routing
- triage:engineer: steps for the key binding in view 2, the Dashboard Issues box and the detail page, plus the confirm prompt, the controller action (dry-run honoured), toasts, fake-client tests, prompt goldens and the docs/proposal.md update.
- worker engineer: UI and controller code change with tests and the docs update.

## Open issues
- The help listing depends on #743, which is planned but has not landed. #743 builds per-view help (helpFor) for view 2 only, and it touches the same files (view.go, stages.go, keys.go). If #743 lands first, the new key goes into its view-2 help section. If not, it goes into today's help text, and the second PR to land must resolve the conflicts. The engineer should also check the proposed key against #743's key map and against #744/#745, which add f/F, / and R.
- The issue asks for the last failure reason in the prompt "if known". The engineer should say where the UI can read that reason without a new GitHub call. If it cannot, the prompt leaves the reason out.
- Retrying a failed job is already a listed maintainer job in .ard/PRODUCT.md (Users). The controller-only side effect matches CLAUDE.md invariant 1, so there is no conflict with the context files.
