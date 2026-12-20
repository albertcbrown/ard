---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lts scanner reports a patch-level release of the docs-site dependency pymdown-extensions (14.0 to 14.0.1). The fix is a narrow change to the lower bound in docs/site/requirements.txt, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the new bound, keep the existing security comment lines, and plan the strict docs build check.
- worker engineer: raise the lower bound in docs/site/requirements.txt and verify the docs build.

## Open issues
- The scanner flags this as a regression of the earlier 14.0 bump (issue 1094). The requirement is a lower bound with no pin, so the scanner will report every new release. A maintainer may want to decide whether bumping the bound for each patch release is the policy they want.
- Issue 1297 (mkdocs-material patch bump) edits the same file, so whichever lands second will need a rebase.
