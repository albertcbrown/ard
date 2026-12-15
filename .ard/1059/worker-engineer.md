---
role: engineer
status: done
attempt: 1
---
Makes every unchecked error return in the listed internal/servecmd files explicit (`_ =` / `_, _ =`, or a checked call in test setup), so the errcheck linter no longer reports them. Behaviour is unchanged. The branch already holds this complete implementation from an earlier run; this run only re-verified it.

## Changes
- Production files (cfgloader, clone, reaping, rebuild): best-effort writes and cleanups are discarded explicitly, including deferred Close/Release calls wrapped in closures.
- Test files (adopt, budget, clone, connect, controls, hostcpu, isolation, jobinfo, limits, reaping): the same pattern for Close/Release/WriteFile/BudgetUp/BudgetDown calls.

## Testing
- `golangci-lint run ./internal/servecmd/...`: no errcheck findings remain in the files this issue lists. The remaining findings are in rebuild_test.go, scannerinfo.go, serve.go, serve_test.go, uilog.go and uilog_test.go, which the plan puts out of scope (sibling issue).
- `go test ./internal/servecmd/`: passes.
- No new tests; behaviour is unchanged.

## Open issues
None.
