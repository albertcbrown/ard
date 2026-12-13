---
role: engineer
status: done
attempt: 1
---
Refreshes the plan against main: adds the linked issue and title to the snapshot's PR hold record, draws Merge · CI cards in the standard card row with a PR cell after the issue number, and makes `o` open the PR. Seven steps with tests, goldens and a docs update. Size M, risk low to medium because the card width logic is shared by all columns.

## Open issues
- The merger's own PR-to-issue link is the worker branch name, and the skip records carry only a PR number. The plan reads the link from recent job records (local, no network), so a PR whose job is outside the recent-jobs window shows PR only. Passing the issue through the skip records is the alternative.
- The previously blocking issues have closed, so the worker can start.
- Open help-page issues edit the same UI files and docs/proposal.md, so conflicts are possible.
