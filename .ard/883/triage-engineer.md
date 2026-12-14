---
role: engineer
status: done
attempt: 1
---
Refreshes the plan for the Composer stage of the lts scanner against main, now that the other language stages have merged. It adds a `composer.jq` (plus a Packagist fallback for manifests without a lockfile), a guarded `composer outdated` step after the Rust step in `scan`, a pinned Composer and PHP in the scanner Dockerfile, recorded fixtures, fail-closed tests and the docs/proposal.md update. Size L, risk medium because the image gains PHP and Composer and Composer reads untrusted manifests.

## Open issues
- The worker must pick the Composer version and read its checksum from the publisher's checksum file; none was fetched here. If no publisher checksum or signature is available, it should stop and ask a human.
- PHP comes from the base image's apt repository, which is not checksum-pinned per package. A maintainer may want to review this. The Ruby, Python, Java and Rust stages avoided new language tools; this one cannot easily do so if `composer outdated` is required by the issue.
- Whether `require-dev` counts as direct is assumed to follow Composer's `--direct` behaviour (included). Confirm if dev packages should be excluded.
- The plan blocks custom `repositories` in `composer.json` (fail closed), as private registries are out of scope.
