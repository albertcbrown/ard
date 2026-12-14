---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found three functions in the internal/ui package that no test runs: Model.WithRelated and blockerRow in related.go, and Model.jobScrollBy in jobpage.go. The fix only adds tests, using the existing related_test.go and jobpage_test.go, and does not change behaviour. The engineer can plan it alone.

## Routing
- triage:engineer: name the tests to write, for example a WithRelated call plus a related-items view that renders a blocker row, and paging in the job page that calls jobScrollBy. The tests must call WithRelated by name.
- worker engineer: add the tests to the internal/ui package and run make lint test.

## Open issues
- Issues 984 and 985 are also missing-tests findings in internal/ui. They may edit the same test files, so their pull requests could conflict when they merge.
