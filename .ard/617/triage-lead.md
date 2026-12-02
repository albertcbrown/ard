---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found that two exported methods on the GitHub fake, ListPRFiles and SetPRFiles, are never run by the test suite. The fix is to add tests inside the fake package. Production code and user-visible behaviour stay the same, so only the engineer needs to plan it.

## Routing
- triage:engineer: plan tests that call SetPRFiles and then ListPRFiles, covering the empty, set and error cases, and give the test command.
- worker engineer: add the tests in internal/github/fake.

## Open issues
None.
