---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Adds a per-file "replace with starter" toggle to the starter update dialog, and a matching repeatable CLI flag on `ard init --pr`. Toggled files are overwritten with the starter version and get a fresh lock hash. The change stays on the existing ard-init branch and human-merged PR path, so it respects invariant 3. The only triage role available is the engineer, who will plan it.

## Routing
- triage:engineer: implementation steps across internal/ui (dialog row marking and count line), internal/keymap (new remappable key), internal/initcmd and internal/starterdrift (replace set, lock hash update, exclusion of config.yaml and the context docs), plus golden tests, a GitHub-fake test and the docs/site updates.
- worker engineer: Go code change with tests and doc updates in one PR.

## Open issues
- #1378 changes the same starter update dialog. The two PRs may conflict, so landing them one after the other is safer.
- The feature writes files under .ard/ only at run time and only through the ard-init PR, never directly. That fits the PRODUCT.md non-goal about ard writing main (Non-goals section). The worker changes Go code and docs only. It does not edit the .ard/ role or config files itself.
- No product-manager, architect, designer or documentation-planner triage roles exist in this repository. The engineer's plan has to cover the user-visible key, the CLI flag and the docs on its own.
