---
role: documentation-planner
status: done
attempt: 1
---
Lists the proposal, configuration and troubleshooting updates, plus the reviewer roles, getting started, install, command center and operations pages. They say which roles are skipped without an agent image, what that means for pull request reviews and how to fix it, including a starter Dockerfile copy that fails to build even with the image set.

## Open issues
- Conflict with `.ard/VISION.md`, Principles ("Fail closed"): skipping the security reviewer lets pull requests merge without that review. The docs plan states this plainly; a maintainer should confirm the behaviour.
- This repository's own copy of the security-review Dockerfile needs a maintainer to update it, since workers may not edit it.
