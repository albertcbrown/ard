---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This issue asks ard to find dependencies between open issues and set GitHub's "Blocked by" links itself. The engineer role suggests them in its result frontmatter, and the controller adds file-overlap and migration links deterministically, posts one comment explaining them, avoids cycles and remembers links a person removed. The prerequisite (#756, honouring native Blocked by) has already landed, so the work can start. The engineer is the only triage role in this repository, so it plans the whole change.

## Routing
- triage:engineer: the change spans several packages: the result-file parser and validation, a new untrusted input file listing other open plans, the controller's overlap and migration detection, the GitHub effect layer (adding dependencies, with dry-run), state for removed links, the starter prompts in `internal/roles/`, and `docs/proposal.md`. The plan needs the steps and the fake-GitHub test plan the issue lists.
- worker engineer: a Go code change with table tests, the starter-prompt updates and the docs update in one PR.

## Open issues
- The issue also wants the live prompts under `.ard/triage/` updated. Those are protected paths that agents may not change (`.ard/config.yaml`, merge.protected_paths; PRODUCT.md, Non-goals). The plan must leave them out of the worker's PR and list syncing them as a separate step that a human makes in their own PR. This is a minor conflict, and the issue itself already asks for it to be handled this way.
- No architect, product-manager, designer or documentation-planner triage role exists, so the engineer also covers the design choices. These include a new result-frontmatter key, persisted state for removed links, and the new GitHub write path. A maintainer should check those choices closely when approving the plan.
- The eng-review finding on #756 about which actors' links count is still open. The rule for respecting removals in this issue relies on knowing who removed a link, so the plan should say how it detects a removal.
