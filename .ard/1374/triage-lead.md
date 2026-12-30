---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Changes which files the reviewer job gets. On the first round it no longer gets the worker's report and logs, or ard's own summary comments. On later rounds it gets only the per-finding notes. The change also adds a framing question to the starter eng-review prompt and updates the proposal. This is controller code in internal/reviewer plus the starter prompt and docs, so it goes to the engineer for planning and implementation.

## Routing
- triage:engineer: plan the changes to how reviewer inputs are mounted (internal/reviewer/run.go), how ard's own summary comments are filtered out of comments.md, the per-finding notes passed on later rounds, the edit to the starter prompt (internal/roles/reviewers/eng-review/prompt.txt), the proposal update (Reviewer loop, starter reviewer), and tests.
- worker engineer: Go change with unit tests, plus prompt and docs edits.

## Open issues
- Agents may not edit the repository's own copy, .ard/reviewers/eng-review/prompt.txt. The worker should change only the starter under internal/roles/. A maintainer must copy the framing question into the .ard/ copy by hand if this repository's reviewer should get it.
- The before-and-after measurement needs two weeks of data after the change merges. It cannot be finished in this PR, so a maintainer should track it separately.
- Only triage:engineer exists. There is no architect role, although the change alters a controller interface (reviewer inputs).
