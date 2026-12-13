---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/roles/scanners/lts/mavenlatest.jq"
    line: 40
    severity: medium
    blocking: false
    message: |
      Duplicate findings with one fingerprint are still possible when the same group:artifact is declared twice in one directory.
      Examples: a catalog plus build.gradle.kts, or a pom with the dependency in two scopes. Neither mavenlatest.jq nor outdated.jq dedupes, so two findings get the fingerprint outdated:<eco>:<dir>:<g:a>.
      Dedupe the emitted records by (ecosystem, dir, package), for example with unique_by, and add a test case.
---
The Maven and Gradle support matches the issue and its tests pass. The one remaining gap, from the previous round, is non-blocking: duplicate declarations of a dependency can yield duplicate fingerprints. Approved.

## Checks
- Lint: not re-run; `make lint` timed out last round, so the result stays inconclusive.
- Tests: `go test ./internal/roles/ -run 'LTS|Lts'` passed.
- Diff coverage: not measured. The shell scanner has no coverage tooling.

## Previous findings
- internal/roles/scanners/lts/scan (duplicate fingerprints): still present. No dedupe was added, now reported at mavenlatest.jq line 40.
