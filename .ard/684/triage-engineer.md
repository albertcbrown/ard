---
role: engineer
status: done
attempt: 1
---
Adds a gitx helper that unlocks and prunes a lane worktree entry only when its directory is missing and its lock reason is exactly the one git writes during an add. The committer calls it before each of its four worktree adds and logs `committer.lane_recovered`. Size M, risk low to medium.

## Open issues
- The committer's four add sites (create, update, merge, init) all get the recovery. The issue names only "a lane", so a maintainer may want to confirm init is included.
- No documented list of committer log events was found; the worker should add the new event to one if it finds it.
