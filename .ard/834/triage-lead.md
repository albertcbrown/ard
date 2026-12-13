---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found seven low-severity errcheck findings in internal/effects. Most are in tests. Two production files are affected: dryrun.go, which writes to a hash, and ledger.go, which closes files. The fix stays inside one package and changes no behaviour or interface, so only the engineer needs to plan it.

## Routing
- triage:engineer: decide how to handle each unchecked error. Tests should fail on a setup error. Writes to the hash in dryrun.go can never fail, so they can be discarded explicitly. Errors from closing files in ledger.go should be checked or deliberately ignored. Confirm that `make lint test` passes.
- worker engineer: small code change in one package, checked by the configured lint and test run.

## Open issues
- Closing a file in ledger.go happens on its error and write paths. Returning that error, rather than discarding it, could change what callers see, so the plan should say which choice it makes.
- Lint issues #832 and #833 cover other packages and touch different files, so they do not overlap with this one.
