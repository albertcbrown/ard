---
role: lead
status: done
attempt: 1
next: [triage:product-manager, triage:architect, triage:designer, triage:documentation-planner, triage:engineer]
worker: engineer
---
This is a large, clearly specified feature: a read-only operator pane docked in the command center, with a resumed agent session, persona files from a new `.ard/agents/` role tree, a redacted event feed, a sandbox and an operator budget scope. It touches the UI, agent stages, executor isolation, config, budgets, the starter and the docs, so every triage role adds a section before the engineer worker implements it, and the plan should split it into the phased PRs the issue outlines.

## Routing
- triage:product-manager: new user-visible feature; turn the behaviours and acceptance list into requirements and pin down what v1 excludes (no actions, which belong to the v2 issue).
- triage:architect: spans many packages (ui, agent, claude adapter, executor/envpolicy, state DB meta and events cursor, mirror, snapshot ring, redact, roles, initcmd, starterdrift, config); adds a new agent stage, a fifth role tree, a new budget scope and new stored state; must settle the host sandbox versus Docker isolation and the PR split.
- triage:designer: new docked pane, zoom and focus keys, short-terminal collapse, first-run hint, pause and cost messages, header spend, help and footer hints on every screen.
- triage:documentation-planner: new config keys (`ui.operator`, `operator.wake`, operator budget), new keys, a new role tree and protected-path defaults; the proposal and docs site must change with each phase.
- triage:engineer: implementation steps per phase, golden updates at the listed sizes, the fake-adapter resume test, the token and private-key isolation integration test and the redaction test.
- worker engineer: Go code, tests and docs changes.

## Open issues
- Size: the issue itself rates phase P3 as L and suggests one PR per phase. A maintainer may want to approve the split, or the P3 plan, by hand even though `require_approval` is false.
- Security: the operator runs as an agent process on the host when no agent image is set, and must not be able to read the App private key, gh credentials or the rest of `~/.ard`. This is in line with the invariants in .ard/PRODUCT.md (Quality bar, Non-goals: agents acting on GitHub), but security-review should give it close attention.
- Human-owned files: the persona and rules files under `.ard/agents/main/` in this repository are human-owned, and the worker diff guard rejects `.ard/*`. The worker should change only the embedded starter (internal/roles) and the code. A maintainer adds this repository's own `.ard/agents/main/` through `ard init --pr` or by hand.
- Dependencies: the issue says the snapshot wiring from #1370 must be fixed first for the status answer, and it relates to #1375 and #1378, which are still open. #1378 also changes internal/ui keys, help and view files, so the two plans may conflict. The engineer should check whether #1370 has landed and suggest dependency links. The v2 (#1389) and v3 (#1390) issues build on this one.
