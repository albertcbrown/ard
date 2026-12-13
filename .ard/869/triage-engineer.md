---
role: engineer
status: done
attempt: 1
---
Moves the issue list handler and the issue detail arms of the key handler in internal/ui onto actions from the key map. Input mode, the filter bar and the y/N prompt keys stay fixed. The plan has seven steps and remap tests for both screens. Size M, risk medium because it changes how every key on two screens is dispatched.

## Open issues
- The filter bar has no registered actions, so it stays as fixed input mode. New filter-bar actions would be a separate issue.
- The issue list footer (`ilFooter`) and the detail footer still show literal keys. Making them read the effective keys is outside this issue's "handlers" scope and is left for the help and footer follow-ups.
- Issues #868 and #870 edit the same handler in internal/ui/keys.go; land them one at a time.
