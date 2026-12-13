---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/roles/scanners/lts/scan"
    line: 148
    severity: low
    message: |
      Step 7 resets `gems.jsonl` with `: >` before the lockfile loop, but the loop appends to `gemlock.jsonl`, which is never reset.
      It works because `$tmp` is fresh, and the `[ -f gemlock.jsonl ]` guard handles the no-lockfile case. Initialising `gemlock.jsonl` the same way would make the guard unnecessary.
---
The Ruby check parses Gemfile.lock as text, never evaluates a Gemfile, and asks rubygems.org once per distinct direct gem. It fails closed on registry, parse and private-source errors, and the hermetic and golden tests cover all of this. The docs, the fixtures, CAPTURE.md and regen.sh are updated. Approved; the only finding is a low-severity nit.

## Checks
- Lint: `make lint` (go vet plus gofmt) timed out when run over the whole repo. I ran `go vet ./internal/roles/ ./internal/initcmd/` and `gofmt -l internal` instead. The only output was a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a deliberately broken testdata file the change did not touch.
- Tests: `go test ./internal/roles/ -run 'LTS|Lts|Gem' -cover` passed. Coverage is not meaningful here because the code under test is shell and jq, which Go coverage cannot see. I checked coverage by reading the tests instead:
  - `TestLtsScanHermetic` covers the fingerprints, titles and severities, and the skipping of vendor and testdata. It also covers the Gemfile without a lockfile case and the git/path skips, and checks that exactly 5 gems are requested.
  - The fail-closed cases are curl failure, HTTP 404, a gem with no recorded answer, and a private gem source.
  - `TestLtsGemlockGolden` and `TestLtsRubygemsGolden` cover the two jq programs.
- Fetched files: the rubygems fixtures are recorded and listed in CAPTURE.md, and a `regen.sh` target exists. rubygems.org publishes no checksum file, so there is nothing to verify. No new tool was added to the Dockerfile; curl and jq were already there.
- I did not re-run the full suite or the network capture.
