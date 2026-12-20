---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner reports that the exported method Finisher.Tidy in internal/reaper/finish.go has no test that calls it by name. The fix is a test-only change inside one package, so only the engineer needs to plan it.

## Routing
- triage:engineer: plan a unit test that calls Finisher.Tidy by name and covers its branches: outcomes that keep the worktree, a normal close-out that cleans up and marks the job cleaned, a cleanup error, and an empty handle or nil Cleaner. Reuse the existing reaper test harness.
- worker engineer: add the test in the internal/reaper package. No production code changes.

## Open issues
- Open issue #1251 plans changes to internal/reaper/reaper.go and reaper_test.go. Putting this test in its own file, or in finishwith_test.go, avoids conflicts with that work.
