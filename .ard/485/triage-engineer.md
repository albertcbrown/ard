---
role: engineer
status: done
attempt: 1
---
Adds unit tests in internal/config that call TokenCount.String, TokenCount.MarshalYAML (including a YAML round trip) and LabelRunes (including multibyte input). No production code changes. Size S, risk low.

## Open issues
None.
