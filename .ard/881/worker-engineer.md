---
role: engineer
status: done
attempt: 1
---
Adds an outdated direct dependency check for Java / Kotlin to the lts scanner. Poms and Gradle version catalogs / literal coordinates are parsed with yq (no project code, mvn or gradle is run) and compared with Maven Central's maven-metadata.xml. Severity is medium for a new major, and a malformed manifest or registry failure fails the run.

## Changes
- scanners/lts: new maven.jq, gradle.jq, gradlescript.jq and mavenlatest.jq, plus the matching steps in `scan`.
- lts tests, fixtures (maven metadata, pom, catalog, build scripts) and CAPTURE.md.
- docs/proposal.md: lts paragraph and table row.
- internal/initcmd/initcmd_test.go: the starter tree list now includes the four new lts files.

## Testing
The previous run failed only in `TestInitOpensPR`: its hardcoded starter tree lacked the new lts jq files. I added them to `starterTree`; `go test ./internal/initcmd` now passes. In that run the roles package and all others already passed.

## Open issues
None.
