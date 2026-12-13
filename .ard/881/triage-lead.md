---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Adds a Java/Kotlin stage to the built-in lts scanner's outdated-dependency check: a Maven pom parser and a Gradle version-catalog parser that feed the existing shared outdated.jq, plus fixtures, tests and the proposal paragraph. The Go stage that supplies the shared parts has already landed (#887), so this can start now, and it stays within one built-in role, so the engineer alone can plan it.

## Routing
- triage:engineer: implementation steps for the pom and catalog parsing, Maven Central metadata lookups, pre-release filtering, the major-version severity rule, the skip-with-stderr path for Gradle scripts, the fail-closed paths and the recorded fixtures.
- worker engineer: changes to the scan script, new jq programs, tests and fixtures under internal/roles/, and the docs/proposal.md update. Network access is available for capturing registry fixtures.

## Open issues
- The sibling lts stages (#878, #879, #880, #882, #883, #884) edit the same scan script, Dockerfile and proposal paragraph, so expect merge conflicts if several run at once. Landing them one after another avoids that.
- The planned approach parses manifests and needs no new tool in the image. If the plan does add a tool, it must be pinned in internal/roles/scanners/lts/Dockerfile. Whether the bare "Dockerfile" entry in merge.protected_paths covers that file depends on how the merger matches globs. Either way, the live copy under .ard/scanners/lts/ is protected and stays a separate maintainer PR.
- No architect, product-manager, designer or documentation-planner triage roles exist in this repository, so no other roles were routed.
