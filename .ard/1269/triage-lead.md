---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The owner rewrote this issue, so the earlier plan no longer applies. The new trigger is a parked blocker, meaning one labelled hold or needs-human, rather than an approval. The change has four parts: skip parked candidates when setting overlap and migration links, reverse or drop ard-set links when a blocker becomes parked, ignore docs/site in overlap detection, and add a delete-link write through the effect layer. Engineer is the only triage role and the only worker here, so it plans the change and then implements it.

## Routing
- triage:engineer: write a new plan covering internal/deps (skip parked candidates, add the fixed docs/site ignore next to the existing docs/proposal.md ignore), the release pass on the triage gate's wait path, and `DeleteBlockedBy` on the GitHub writer, the fake and the live, dry-run and mirrored effects. The plan also covers the blocked_by_parked gate_wait log, table-driven tests on the GitHub fake, and the docs/proposal.md update.
- worker engineer: Go change across internal/deps, the triage gate, the GitHub writer and fake, and the effects layer, with tests and the docs update.

## Open issues
- The previous plan, which was triggered by approval, is superseded. The engineer should write a new plan, not edit the old one.
- The change spans several packages and adds a method to the public GitHub writer interface. No architect role exists, so the engineer plan must settle these design points: how a link set by ard is told apart from one a human added (using issue_deps), and how a reversal is checked against cycles, `closeout.MaxBlockedBy` and the Removed set.
- The issue asks to build on #1318 without depending on it. The plan should check whether #1318 has merged and stay correct either way.
- Several open issues plan to edit files this change also touches, for example #1337 also edits docs/proposal.md. Ignoring docs/site and skipping parked candidates should keep new overlap links few, but maintainers should still expect some ordering against those issues.
