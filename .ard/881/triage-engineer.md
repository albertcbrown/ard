---
role: engineer
status: done
attempt: 1
---
Refreshes the plan against main now that the Go, npm, gems and Python stages have landed: it adds Maven pom and Gradle version-catalog parsing to the lts scanner with `yq` (no new tool), Maven Central metadata lookups, pre-release filtering and the shared `outdated.jq`, following the Python stage's pattern. Size L, risk medium because it edits the shared scan script and builds registry URLs from repo text.

## Open issues
- The sibling lts stages (#882, #883, #884) edit the same scan script and proposal paragraph, so conflicts are likely unless they land one at a time.
- A Maven Central 404 now fails the run (earlier draft skipped it), matching the Python and gems stages and the issue's fail-closed rule; a maintainer may prefer a skip for internal artifacts.
- Maven parent poms, BOM imports and Gradle build scripts beyond literal coordinates are not resolved; such dependencies are skipped with a stderr line.
