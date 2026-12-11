---
role: engineer
status: done
attempt: 1
---
Cards in the command center's Issues view now show a role's stage prefix only when it differs from the card's column (`scanner:cve` in Intake keeps it; `review:eng-review` in Review shows `eng-review`), with one rule shared by running and queued cards.

## Changes
- internal/ui/stages.go: new `stageLabel`, `cardRole` and `queuedStageOf`. Running cards use `cardRole` with the column from `stageOf`. Queued cards use `queuedStageOf` for both column and prefix.
- internal/ui/stages_test.go: new `TestCardRole` (table) and `TestBuildStagesRolePrefix`. The busy fixture's queued class is now `review`, the pool's real class name, instead of `reviewer`.
- internal/ui/testdata/stages-*-busy.golden: regenerated (only the queued card's title text changed).
- docs/proposal.md: view-2 card description explains the rule.

## Testing
`go test ./internal/ui` passes after `-update` on `TestStagesGolden`. gofmt and go vet are clean on internal/ui. I did not run the full repository suite.

## Open issues
- The pool's class names are `review`, `worker`, `triage` and `scanner`, so they match stage names. A queued `triage` card is still placed in Work (existing placement, kept), so it shows `triage:lead`.
