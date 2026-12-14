---
role: engineer
status: done
attempt: 1
---
Refreshes the plan against main now that the agents, master-detail and timeline stage has merged. It moves the issue list handler and the issue detail arms of the key handler in internal/ui onto actions, with remap tests. Size M, risk medium because it changes key dispatch on two screens.

## Open issues
- The reload and search routing for views 2 and 6 was already done by the earlier stage, so the plan no longer touches it.
- The filter bar has no registered actions and stays as fixed input mode; new filter-bar actions would be a separate issue.
- The footers still show literal keys; making them follow the effective keys belongs to the help and footer follow-ups.
- Issue #870 edits the same handler in internal/ui/keys.go; land them one at a time.
