---
role: architect
status: blocked
attempt: 1
---
No design was written, because review routing needs a test-engineer stage to route to, and the checked-out code has none. It waits on test-first stage 2 (#1406, worker order and hand-off) and on stage 3 (#1407, the gates and the test-file edit guard), which decides what each worker may change and must pass in a review round.

## Open issues
- Waits on #1406 and #1407 reaching the default branch; #1407 itself waits on #1405 and #1406. Run the architect again after they land.
- For that run: a review round record (internal/reviewfix/round.go) names a single worker, and the reviewer takes the worker role from the PR branch name. Routing has to fit whatever stage 2 does with both.
- The stage 3 design should say how the red check and the edit guard behave in review and conflict rounds, when the code already exists and a new test may pass at once.
