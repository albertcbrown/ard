---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
A narrow bug fix in the operator event feed: errors caused only by the feed's own context being canceled at shutdown should not be logged as feed errors, which also removes a flaky test. The change stays inside one package plus its tests, with no user-visible or documented behaviour change, so only the engineer needs to plan it.

## Routing
- triage:engineer: steps to suppress context-cancellation errors in the feed's failure path while still logging real store errors, plus unit tests with a blocking store fake and a repeated race run of the servecmd test.
- worker engineer: code change in internal/operator with unit tests.

## Open issues
- Open issue 1431 (missing tests in internal/operator) also names internal/operator/feed_test.go. The two may touch the same test file; the engineer should check whether to order them or merge the test additions.
