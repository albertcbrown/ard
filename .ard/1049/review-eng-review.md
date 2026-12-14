---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/roles/dockerbuild_test.go"
    line: 211
    severity: high
    blocking: true
    message: |
      The image tag for this repo's own `.ard/` roles is invalid, so `make roles-build` fails on them.
      For `../../.ard/scanners/lts` the code builds `ard-rolecheck:.ard-scanners-lts`; I ran the same expression and got that value. A Docker tag cannot start with a period, so `docker build -t` rejects it. The issue asks for the `.ard/<type>/<name>/` roles to be built. The `..-` strip also runs over the whole tag, not just the path.
      Fix: build the tag from the cleaned path with leading `.` and `-` trimmed (for example strings.TrimLeft(x, ".-") after the replacement) and prefix it afterwards. Also run the build for a `.ard` role in the test.
  - file: "internal/ui/dashboard_test.go"
    line: 816
    severity: low
    message: |
      The row-marker expectation `c.failing > 0 && !c.warn || c.warn && sz[1] == 24` is hard to read and ties the test to layout details (the warning pushing the row out at 120x40). Split it into explicit per-size expectations.
  - file: "internal/snapshot/snapshot.go"
    line: 705
    severity: info
    message: |
      FailingThreshold is duplicated from scanner.FailingThreshold. TestFailingThresholdsAgree guards it, which is acceptable.
---
The dashboard, scanner page, log and per-scanner count logic match the issue and are well tested. The role-image build test, however, produces an invalid Docker tag for the repo's own `.ard/` roles, so part A does not work for them.

## Checks
- `make lint`: `go vet ./...` stops with a parse error in `internal/roles/testdata/docs/skips/src/_x.go`. That file is not in the change, so it is not reported. The rest of lint was not reached.
- `go build ./...` and `go vet -tags dockerbuild ./internal/roles/`: clean.
- `go test -cover` on scanner (91.6%), servecmd (81.1%), ui (94.2%) and snapshot (92.4%): pass. `trackFailure`, `ReadHealth`, the snapshot wiring and the UI additions are all exercised by the new tests.
- I did not run `make roles-build`: it needs a long Docker and network build, and the change added it. I checked the tag expression with a small Go program instead.
- The issue asks the PR to name the CI job that should call `make roles-build`. The change does not say so; that belongs in the PR description.
