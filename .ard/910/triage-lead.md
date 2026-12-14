---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Part 4 of the log controls split adds a regex filter, a highlight-only search mode and next/previous match to the shared log viewport, across view 3's Log tab, the job page and the scanner page. Parts 1 to 3 have already landed: the shared viewport is in internal/ui/logview.go and full screen merged in #909. So this can start now and goes to the engineer for planning and implementation.

## Routing
- triage:engineer: implementation steps for filter input capture, the search mode key, highlight ordering, the line cache key and the listed tests and goldens. The design is already reviewed in the parent issue, and engineer is the only triage role in this repository.
- worker engineer: code change in internal/ui with unit tests and goldens.

## Open issues
- The issue leaves the search mode key to the plan. The parent design suggests ctrl+f, or tab inside the filter input. The engineer should pick one and check it against the key map registry and help.
- Open issue #954 also names internal/ui/jobpage.go and internal/ui/scannerpage.go, but only for docs troubleshooting, so a conflict is unlikely.
- The parent design asks for docs/proposal.md updates. The plan should say which of them belong to this part.
