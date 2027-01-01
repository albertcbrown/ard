---
role: documentation-planner
status: done
attempt: 1
---
Lists the user pages, proposal, layout and README lines to update so they describe a running read-only operator instead of a placeholder. The main additions are its sandbox and credential rules, its budget and wake behaviour, and a troubleshooting entry. No new config keys are documented.

## Open issues
- `.ard/PRODUCT.md` (opening section) says agents only read and write files in a worktree. The planned operator has no worktree and works in its own data directory. The lead or a maintainer should decide whether that wording needs an owner edit.
- The security page should state plainly that in host mode the file limits depend on the claude CLI, not on an OS sandbox.
- The isolation test's final name and command are not known until it is written; the security page should use the real ones.
