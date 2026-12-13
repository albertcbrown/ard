---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/roles/scanners/lts/scan"
    line: 489
    severity: medium
    blocking: false
    message: |
      Duplicate findings with one fingerprint are possible when the same group:artifact is declared twice in one directory.
      Examples: a catalog plus build.gradle.kts, implementation plus testImplementation, or a pom with the same dependency in two scopes. outdated.jq does not dedupe, so the scanner emits two findings with the same fingerprint outdated:<eco>:<dir>:<g:a>.
      Dedupe the records by (ecosystem, dir, package) before outdated.jq, for example with unique_by in mavenlatest.jq, and add a test case.
---
The Maven and Gradle support matches the issue. It parses poms, catalogs and literal script coordinates as data, never runs mvn or gradle, fails closed on registry errors, including a 404, and updates the proposal. One non-blocking gap remains: duplicate declarations of a dependency can yield duplicate fingerprints.

## Checks
- Lint: `make lint` timed out after 2 minutes. The only output seen was an unrelated parse error in a testdata file, so the lint result is inconclusive.
- Tests: `go test ./internal/roles/ -run 'LTS|Lts'` passed. It covers the Maven, Gradle and Java scan tests, which include 404, malformed input, pre-release-only metadata, missing yq and an unparseable script.
- Diff coverage: not measured. The shell scanner has no coverage tooling, so I judged coverage from the test cases above.
