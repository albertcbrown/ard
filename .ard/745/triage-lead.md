---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This adds a read-only controller loop, `issues`, that lists open issues and recently closed ones from GitHub and replaces the command center's issue cache. It also adds a new `R` key that wakes that loop through the existing run-now path, so the UI itself still makes no GitHub call. The engineer is the only triage role in this repository, so the engineer plans the loop, the config key, the UI key and toasts, the tests and the update to docs/proposal.md.

## Routing
- triage:engineer: implementation steps across servecmd (the loop and run-now), snapshot (the open and closed cache sets), config (`intervals.issues`), ui (the `R` key, toasts and help) and docs/proposal.md, plus a test plan that uses only the GitHub fake.
- worker engineer: code, tests and docs change in this repository, verified with `make lint test`.

## Open issues
- The issue leaves two points for the owner to confirm: the 7-day window for closed issues, and whether `R` also works on view 1. The plan should pick a default and flag it.
- The issue names #740 as a dependency for naming only. This work can start before #740 lands, but the help and docs wording may need to match whatever #740 ends up calling the view.
- The footer item depends on #743. If #743 has not landed, the plan should say how to handle it.
- No reviewer has a `when:` rule in .ard/config.yaml, so eng-review runs by default.
