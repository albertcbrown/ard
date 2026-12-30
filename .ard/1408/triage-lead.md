---
role: lead
status: done
attempt: 1
next: [triage:architect, triage:product-manager, triage:documentation-planner, triage:engineer]
worker: engineer
---
Stage 4 of the test-first split. In review rounds, findings about tests go back to the test-engineer and findings about code go to the engineer. This changes how the controller turns reviewer findings into the next worker round, which affects the reviewer report contract, the worker hand-off and the docs. The architect settles the approach before the engineer writes the steps.

## Routing
- triage:architect: findings must be classified as test or code, either by the reviewers' report format or by the controller. That choice touches the reviewer close-out, the review-round loop and the multi-worker hand-off from stage 2, and it shares files with the fresh-eyes reviewer change from #1374.
- triage:product-manager: a change in user-visible pipeline behaviour (which worker answers a review). It needs acceptance criteria taken from the parent design and kept to this stage's scope.
- triage:documentation-planner: the proposal's review-round description and the docs site pages for reviewers and workers.
- triage:engineer: implementation steps, table-driven tests on the GitHub fake, and dependency links to the earlier stages.
- worker engineer: Go controller change with unit tests and docs.

## Open issues
- This stage builds on stage 2 (#1406, worker order and the test-engineer to engineer hand-off) and probably on stage 3 (#1407, the gates after each worker). Neither has landed and neither has a full plan yet. The triage engineer should confirm the dependencies so ard can link them, and the worker should not start until they land.
- The parent design is in .ard/1372/triage-engineer.md, item 4 of the proposed split. Planners should read it and the #1374 plan for the shared files.
- If the reviewer report format needs a new field, only the starter reviewer prompts under internal/roles may change. The repository's own .ard/reviewers/ prompts are human-owned, so a maintainer has to adopt the updated starters. Starter prompt work is otherwise left to stage 5 (#1409).
