---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds tests only, and each one covers a function the issue names (WithRelated, jobScrollBy, blockerRow). The tests pass and the three functions reach 100% coverage. Approved.

## Checks
- `go test ./internal/ui -run 'TestWithRelated|TestBlockerRow|TestJobScrollByRemappedKeys' -coverprofile=...`: passes. Function coverage: WithRelated 100%, jobScrollBy 100%, blockerRow 100%.
- Lint: `make lint` runs `go vet ./...`, which reports a parse error in `internal/roles/testdata/docs/skips/src/_x.go`. That file is test data this change doesn't touch, so I ignored it. The output was cut at 15 lines, so I can't say whether later lint steps ran. No problems were reported for the changed files.
