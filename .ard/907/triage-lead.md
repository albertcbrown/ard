---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Part 1 of the log controls split: extract one shared log viewport for the view 3 Log tab, the job page file view and the scanner page run log. It adds an explicit autoscroll flag on `s`, a scroll position anchored to entry sequence numbers, the common scroll keys, the indicator, a rendered-line cache and a key map scroll sub-mode. The request is clear and the design has already been reviewed, so it goes straight to the engineer for the plan.

## Routing
- triage:engineer: implementation steps across internal/ui (logtab.go, jobpage.go, scannerpage.go, masterdetail.go, help.go, view.go) and internal/keymap. The plan should cover the anchored-follow tests for trimming and tail replacement, the cache test, the indicator goldens and the docs/proposal.md update.
- worker engineer: Go change in the terminal UI and key map, with unit and golden tests.

## Open issues
- Only the engineer triage role exists. No product-manager, designer, architect or documentation-planner role is configured, although this change alters user-visible keys and output. The issue says the product manager and tech lead already reviewed the design.
- The issue registers the new actions in the key map only. Dispatch through `Resolve` waits for #867–#870, so this part does not need to wait for them.
- Open issues #903, #904 and #872 also plan edits to internal/keymap/keymap.go, internal/ui and docs/proposal.md, so these pull requests may conflict when they merge.
- Parts 2–5 of the split build on this viewport and should wait until this part lands.
