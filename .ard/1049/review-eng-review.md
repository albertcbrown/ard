---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/snapshot/snapshot.go"
    line: 706
    severity: info
    message: |
      FailingThreshold is duplicated from scanner.FailingThreshold. TestFailingThresholdsAgree guards it, which is acceptable.
---
The previous blocking finding (invalid Docker tag for `.ard/` roles) is fixed. The failure tracking, UI, and log changes match the issue and are tested. Approved.

## Checks
- `go vet -tags dockerbuild ./internal/roles/`: clean.
- `go test ./internal/scanner ./internal/ui ./internal/servecmd ./internal/snapshot`: all pass.
- `make lint` was not re-run. It stopped last round on a parse error in an untouched testdata file.
- I did not run `make roles-build`: it needs Docker and a long network build, and the change added it.
- Diff coverage: last round showed the new code was exercised; the tests in this round still pass.
- The issue asks the PR to name the CI job that should call `make roles-build`. That belongs in the PR description.

## Previous findings
- internal/roles/dockerbuild_test.go: resolved. The tag is now built from the trimmed name (`TrimLeft(name, ".-")`) and prefixed afterwards, so `../../.ard/scanners/lts` gives `ard-rolecheck:ard-scanners-lts`, a valid tag.
- internal/ui/dashboard_test.go: resolved. The expectations are now explicit per-size entries.
- internal/snapshot/snapshot.go: still present, info only, no action needed.
