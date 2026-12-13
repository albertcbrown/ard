---
role: engineer
status: done
attempt: 1
---
Adds the linked issue and its title to the snapshot's PR hold record, then draws Merge · CI cards in the standard card row with a PR cell after the issue number. `enter` opens the issue and `o` opens the PR. The plan has seven steps with tests, goldens and a docs update. Size M, risk low to medium because the card width logic is shared by all columns.

## Open issues
- The merger's own PR-to-issue link is the worker branch name, and the skip records carry only a PR number. The plan reads the link from recent job records instead (local, no network), so a PR whose job is older than the recent-jobs window shows PR only. Passing the issue through the skip records is the alternative.
- The blocking issue the ticket names is already on main, so the worker can start now.
- Many open help-page issues edit the same UI files and docs/proposal.md, so conflicts are likely.
