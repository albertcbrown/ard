---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The request changes how ard init writes its lock file: starter files that already match the starter should get lock entries, and the lock should be written even when the only new entries come from unchanged files. The work is in the init command package and its tests, so the engineer plans it and the engineer worker implements it.

## Routing
- triage:engineer: plan the change to lock recording for unchanged files, skipping create-if-absent context docs, the write-when-only-unchanged path including the PR mode, and the listed tests.
- worker engineer: code change in the init command package with unit tests.

## Open issues
- The change touches the code that writes the lock file, not the lock file in this repository. Regenerating this repository's own lock is tracked separately in the related issue, so it is out of scope here.
- Only the engineer triage role exists. Before merging, a maintainer should confirm the user-visible effect: ard init may now open a PR or write a lock where it used to report nothing to do. The docs that describe init's lock behaviour may also need an update.
