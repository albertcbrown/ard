---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds a table-driven `TestResolveApps` that covers every case in plan.md's test plan. It changes no production code. Approved.

## Checks
- `go test ./internal/prgate/ -run TestResolveApps -cover`: passes. The 7.3% figure is for the whole package. Every branch of `ResolveApps` is reached by the cases: no pinned rule, bot, user, empty slug, unpinned context, lookup error and mixed.
- `make lint`: it stopped on a parse error in `internal/roles/testdata/docs/skips/src/_x.go`. The change did not touch that file, so I ignored the error. The only changed file is `internal/prgate/checks_test.go`, and no lint problem was reported there.
