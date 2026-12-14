---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Part E of the issue detail split adds a Related panel to the issue detail page. It covers controller-side GitHub reads for blocking, parent and sub-issue links, fetched lazily with a TTL, a back stack for moving between detail pages, and focus moving between the Jobs and Related panels. The only triage role in this repository is engineer, so it writes the plan. The engineer worker implements it.

## Routing
- triage:engineer: plan the new GitHub client reads and fake, the lazy TTL fetch path through the controller to the UI, keeping blockers on closed issues in the cache, the back stack and panel focus, goldens, and the update to docs/proposal.md.
- worker engineer: Go change across internal/github, internal/snapshot, internal/servecmd and internal/ui, with tests that use the GitHub fake and no network.

## Open issues
- This change spans several packages and alters the cached issue data. No architect, product-manager, designer or documentation-planner role exists here, so the engineer's plan has to cover those concerns too.
- It overlaps with open sibling issues on the same files: Part D (#903) and Part C (#902) both edit internal/ui/detail.go, keys.go, help.go and docs/proposal.md. The key-map work (#871) also edits help and footers. Expect rebases, and plan to land after Part D, which adds the detail-page keys this footer builds on.
- The eng-review reviewer has no when: rule, so it runs on this PR without an explicit request.
