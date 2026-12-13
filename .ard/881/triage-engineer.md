---
role: engineer
status: done
attempt: 1
---
Adds Maven pom and Gradle version-catalog parsing to the lts scanner using the already pinned yq, with Maven Central metadata lookups, pre-release filtering and the shared outdated.jq, plus fixtures, tests and the proposal update. Size L, risk medium because it edits the shared scan script and builds registry URLs from repo text.

## Open issues
- The sibling lts stages edit the same scan script and proposal paragraph, so merge conflicts are likely unless they land one at a time.
- Chosen approach: no new tool and no Dockerfile change, since yq reads XML and TOML. Maven and Gradle are never run.
- The planned handling of an artifact that Maven Central answers 404 for is skip with a stderr line, while any other registry failure fails the run. A maintainer may prefer to fail closed on 404 too.
