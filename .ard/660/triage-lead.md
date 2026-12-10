---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This change widens the push-error classification in the git package. A remote rejection whose only reason is a bare "failed" should count as transient, so the existing close-out retry covers it. The fix is narrow, stays in one package (internal/gitx, which already has table tests for push classification), and adds no new interface or dependency, so only the engineer plans it.

## Routing
- triage:engineer: plan the classifier change in internal/gitx and the table-test cases, including the recorded output and checks that named reasons stay permanent.
- worker engineer: code change with unit tests.

## Open issues
- The bare reason must be matched exactly. Reasons that only start with the word "failed", such as "failed to update ref", already have their own handling, and named reasons like hook declined or protected branch must stay permanent.
- The close-out push failure on the third issue the report mentions may have another cause. The plan should check whether this fix covers it as well.
