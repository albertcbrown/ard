---
role: product-manager
status: done
attempt: 1
---
Requires worker roles to run in a configured or lead-chosen order on one branch, ending in one pull request, with today's single-worker behaviour unchanged by default. The section lists fourteen numbered acceptance criteria and keeps the other test-first stages out of scope.

## Open issues
- A single worker name as text runs the whole configured order when it is last in that order, so running it alone needs the list form. The starter prompts will not teach this until stage 5.
- Until stage 3, an earlier worker's tests are neither run nor checked before the hand-off.
- Turning on a worker order in this repository's own config remains a maintainer action.
