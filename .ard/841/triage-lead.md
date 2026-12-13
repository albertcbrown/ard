---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found three exported methods in internal/timefmt that no test calls by name: Zone.DateTimeSec, Zone.Day and Zone.DayAbbr. The fix only adds tests to the package's existing test file and leaves production code alone, so the engineer plan is all it needs.

## Routing
- triage:engineer: list the test cases, including DayAbbr's fallback when the day does not parse (the one statement no test runs today), and say how to run the tests.
- worker engineer: add unit tests in internal/timefmt/timefmt_test.go.

## Open issues
- Issues #840 and #842 are also missing-tests findings for internal/timefmt and will probably edit the same test file. They name different findings, so this is not a duplicate. Their pull requests may still conflict, and a maintainer may want to merge them one after another or combine them.
