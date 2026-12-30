---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This is a clear, owner-approved change in four parts. It gives needs-human and blocked reports a fixed structure in the starter prompts under internal/roles. Close-out pulls out and stores the decision line. A new "Waiting on you" screen in the command center lists the waiting items, and the digest's waiting section uses the same order. The engineer is the only triage role this repository defines, so it plans the whole change, and the engineer worker implements it.

## Routing
- triage:engineer: implementation steps and test plan across internal/roles starter prompts, internal/closeout, internal/ui with internal/keymap, internal/digest, and the proposal and docs/site pages. The plan should cover golden-file tests at wide and narrow widths, the fallback for reports without headings, and how dry-run records actions in the ledger.
- worker engineer: code, tests and docs changes.

## Open issues
- The change is large: prompt templates, close-out parsing and storage, a new UI screen with actions, and the digest. The triage engineer may want to split it into follow-up issues if one PR would grow too big.
- The issue says "starter prompts", which agents can edit under internal/roles. This repository's own copies under .ard/triage/, .ard/workers/ and .ard/reviewers/ are maintained by people and will not be updated by the worker. A maintainer should sync them by hand after merge if this repository is meant to produce structured reports.
- Open issue #1376 also edits the starter prompts. The two PRs may conflict, so they should land one after the other.
- The digest section from #1252 must already exist for part 3. If it has not landed, the digest part should be split off or deferred.
- PRODUCT.md quality bar (every side effect through the controller, honours dry-run, untrusted text treated as data): the planned design matches it, so there is no conflict.
