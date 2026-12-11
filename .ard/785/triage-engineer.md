---
role: engineer
status: done
attempt: 1
---
Adds a `backupName` check to `checkOne` in the worker diff guard so added or modified files ending in `-e`, `.bak`, `.orig` or `~` are rejected with a hold reason naming the path and the fix, and updates the diff-guard paragraph in the proposal. Deletions stay allowed, and table tests cover rejects, deletions and near-misses. Size S, risk low.

## Open issues
- The requested line in the worker prompt is under `.ard/workers/`, which agents may not change, so a maintainer must add it by hand. The plan leaves that file alone.
- A legitimate fixture named like a backup (for example `foo.orig`) will now be held, as the issue accepts.
