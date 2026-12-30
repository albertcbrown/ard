---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This trims the embedded starter prompts under internal/roles/ (the reviewer and worker prompts first) by removing text that only restates frontmatter rules close-out already enforces. The trust, injection, write-allowlist and needs-human sections stay. The change is confined to the starter prompt files and their prompt tests, and it adds no interface or dependency, so only the engineer plans it.

## Routing
- triage:engineer: audit each starter prompt against the close-out validators (internal/closeout) and decide which passages can go. List the sections that must stay, and plan how the prompt tests in internal/roles/*_test.go keep passing or are updated on purpose.
- worker engineer: edits the prompt text and adjusts the tests.

## Open issues
- Scope is the starter copies in internal/roles/. This repository's own .ard/triage/, .ard/workers/ and .ard/reviewers/ prompts must not be edited by the worker. They pick up the change only through the starter drift / ard-init pull request that a human merges. The starter drift code (internal/starterdrift) already exists, so I am not treating the issue as blocked on that work.
- The one-week comparison of job cost and close-out rejection rate is a follow-up a maintainer has to watch after merge. It is not part of the worker's change.
- Principle 2 in VISION.md (controls sit in code, not prompts) supports this change. Even so, every passage removed must be backed by a close-out check that rejects with a clear error. The planner should confirm that for each passage.
- Possible overlap with open issues that also touch prompts: #1374 (reviewer prompts), #1373 (triage engineer prompt) and #1372 (worker and lead roles). Rebase conflicts in the same prompt files are likely if they land at the same time.
