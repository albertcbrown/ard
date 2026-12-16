---
role: engineer
status: done
attempt: 1
---
Adds unit tests in internal/controller that call SetQueue and Owners by name and, if it still exists, run hasStage. The plan has four steps and touches two existing test files. Size S, risk low.

## Open issues
- The open lint issue 1149 plans to delete hasStage as unused. If that lands first, the hasStage test is skipped and that finding resolves by removal. A maintainer may prefer to pick one of the two approaches.
