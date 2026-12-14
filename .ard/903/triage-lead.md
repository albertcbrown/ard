---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Part D of the issue detail split. It sends the detail page's browser keys through openURL, adds approve, retry and the two hold toggles with state checks that refuse on closed issues, and registers the keys in the key map. The change stays inside the terminal UI and its key map, and it does not depend on the data work in part A, so it goes to the engineer for steps and a test plan.

## Routing
- triage:engineer: implementation steps for the detail-page key arms in internal/ui (keys.go, detail.go), the key map entries, the refusals in each issue state, the key and failing-opener tests, and the help and docs/proposal.md updates.
- worker engineer: UI code change with unit tests.

## Open issues
- The issue names `internal/ui/keymap.go`, but the key map lives in `internal/keymap/keymap.go`. The plan should target that file.
- The detail key arms were moved onto key-map actions in #869, which looks merged. The plan should build on those actions and not add raw key strings. Help and footer text overlaps with the still-open #871, so expect some rebase friction there.
- Parts B (#901) and C (#902) are open and also touch the detail and job pages. Expect merge conflicts in internal/ui, but nothing blocks this part.
