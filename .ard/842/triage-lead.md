---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner reports that one exported method in the timefmt package has no test that calls it by name. The fix is a small unit test with no change to production code, so only the engineer needs to plan it.

## Routing
- triage:engineer: name the test file and the assertion for the method's fixed seconds-precision clock format.
- worker engineer: add the unit test and run the module's tests.

## Open issues
- Issues 840 and 841 report other missing-test findings in the same package, so their branches will probably edit the same test file. The findings differ, so this issue is not a duplicate. Whichever pull request lands later may need a rebase.
