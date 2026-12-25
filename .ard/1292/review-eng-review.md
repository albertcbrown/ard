---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds table tests for `hasARDLabel`, `wantPRDetail` and `wiring.diskDenied`, the three functions the issue lists. They pass, and they cover the nil-gate path and the low-disk path. Approved.

## Checks
- `go test ./internal/servecmd -run 'HasARD|WantPR|WiringDisk' -cover`: passes.
- `go vet ./internal/servecmd` and `gofmt -l internal/servecmd`: clean.
- `make lint`: the run stopped on a parse error in `internal/roles/testdata/docs/skips/src/_x.go`. The change doesn't touch that file, so I ignored it.
- Diff coverage: the change adds only test code. The three target functions are now executed.
