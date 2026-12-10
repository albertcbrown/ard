---
role: engineer
status: done
attempt: 1
---
Makes the conflict-round check search the first-parent path from the PR head back to the round's head for the merge, and tolerates only close-out commits for that issue after it. Size S to M, risk low. The plan has six steps and new test cases for the three scenarios plus a few edge cases.

## Open issues
- A code commit after the merge is treated as not resolved by this check, which keeps the cap. The issue asked for it to be judged by the normal rule; that is ambiguous, so a maintainer may prefer to treat the merge as landed and let reviewers rerun instead.
- PRs already capped as needing a human will not clear on their own and need re-queuing by hand.
