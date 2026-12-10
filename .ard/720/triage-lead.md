---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This adds a confirmed shift-H key to the `ard serve` command center. The key adds or removes `ard:hold` on the selected issue through the controller's effect layer. It also moves view 2's needs-human toggle to `h` and leaves stage movement on the arrow keys only. The change sits in `internal/ui` and `internal/servecmd`, with docs and golden updates. The needs-human toggle from #712 has already merged (#716), so the engineer can reuse its injected label function and prompt type, and only the engineer's plan is needed before the work starts.

## Routing
- triage:engineer: plan the key handling in each view and the drill-in, the view-2 key remap, the servecmd wiring that reuses #712's injected label function with dry-run, the tests and goldens, and the updates to `docs/proposal.md` and the help screen.
- worker engineer: UI and servecmd code change with key tests, servecmd tests against the GitHub fake, golden frames and docs.

## Open issues
- The issue detail page from #718 has not landed. The plan for #718 stopped at size XL, so this issue should cover the list views and the drill-in now and leave the detail page to whichever change lands second.
- The view-2 remap changes keys that #712 shipped. The help screen, the footer and #712's view-2 key tests must change together.
