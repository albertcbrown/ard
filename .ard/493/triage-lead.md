---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported DryRun methods in internal/effects with no doc comments. The fix is comment-only, in one file, with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the three methods and plan comments that start with each method's name. They should describe the dry-run behaviour (the effect is recorded, not sent to GitHub), in the same style as the other DryRun methods that already have comments.
- worker engineer: add the doc comments in internal/effects/dryrun.go and run the configured lint and test target.

## Open issues
- Several nearby DryRun methods, such as RemoveLabel, UpdateLabel, CreateComment, UpdatePR and MarkReady, also seem to lack doc comments. They may belong to sibling docs issues. The worker may document them too, which would close those findings early, but this is optional.
