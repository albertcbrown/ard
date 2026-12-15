---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lts scanner reports that the docs site's lower bound for idna (3.15) trails the latest release (3.22). The fix is a minor-version bump of one lower bound in the docs-site requirements file: a narrow change that needs only engineering triage.

## Routing
- triage:engineer: confirm that 3.22 is the right floor, keep the existing security-advisory comment accurate, and plan a check that the docs site still builds.
- worker engineer: bump the idna lower bound in the docs-site requirements file.

## Open issues
- Issue #1095 (certifi) and issue #1094 (pymdown-extensions) change the same requirements file. Their branches may conflict, so a maintainer may want to land them one at a time.
