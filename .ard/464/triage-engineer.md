---
role: engineer
status: done
attempt: 1
---
Makes `ard init` record starter hashes for files that already match the starter (except create-if-absent context docs) and write the lock when only those entries are new, in both local and `--pr` modes. The plan has five steps, with tests for each case. Size S to M, risk low to medium because init may now write or propose where it reported nothing before.

## Open issues
- The user-visible change (a lock-only write or PR where init used to report nothing to do) should be confirmed by a maintainer.
- A version bump alone does not trigger a write; the plan treats that as intended.
- Docs wording on the lock is updated in the plan (getting-started and proposal).
