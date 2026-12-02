---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found three option constructors in the GitHub client conformance suite that no default-build test runs. The fix only adds tests inside one test-only package, so the engineer plans it and the engineer worker implements it.

## Routing
- triage:engineer: plan unit-build tests that call WithEventualConsistency, WithRequiredCheck and WithRulesUnavailable by name and run them, for example against the in-memory fake.
- worker engineer: test-only change in internal/github/clienttest.

## Open issues
- These options are probably used only by the integration-tagged run against real GitHub, and the scanner measures only the default build. A test in the default build has to make the fake behave in a way these options' assertions accept (a reported required check, an unavailable rules API). Otherwise the test should exercise the options directly without running the full suite.
