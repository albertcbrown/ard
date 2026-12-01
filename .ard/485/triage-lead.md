---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found three exported functions in the config package that tests never call directly: two TokenCount methods and LabelRunes. The fix is to add unit tests in internal/config and leave production code alone, so only the engineer needs to plan it.

## Routing
- triage:engineer: name the test cases for TokenCount.MarshalYAML, TokenCount.String and LabelRunes, and give the test command.
- worker engineer: add the unit tests in internal/config.

## Open issues
None.
