---
role: product-manager
status: done
attempt: 1
---
Requires a Tests section in the plan, written by the lead and completed by the engineer, that stops the issue for a maintainer when it is invalid or unfinished, and sends docs-only and config-only issues to the engineer alone. The section has nine numbered acceptance criteria and keeps stages 2 to 5 out of scope.

## Open issues
- The bad-tests comment must give the line number within plan.md, not within the Tests section. The implementation steps parse the section text alone, so the worker needs to add the section's starting line.
- Docs-only routing is a starter prompt rule, and a plan with no Tests section passes, so code enforces neither. Principle 2 in .ard/VISION.md (section Principles) prefers controls in code; this reads as a routing judgement rather than a guard, so it was treated as a minor, interpretive point.
- This repository gets the new behaviour only after a maintainer adopts both the lead and engineer starter prompts.
