---
role: engineer
status: done
attempt: 1
inputs:
  - path: internal/roles/testdata/lts/composer/laravel.outdated.json
    provider: worker
    url: https://repo.packagist.org/packages.json
  - path: internal/roles/testdata/lts/composer/packagist/laravel__framework.json
    provider: worker
    url: https://repo.packagist.org/p2/laravel/framework.json
---
Adds a Composer stage to the built-in lts scanner: a new `composer.jq` (plus a Packagist fallback for manifests without a lockfile), a guarded `composer outdated` call in `scan`, a pinned Composer and PHP in the scanner Dockerfile, recorded fixtures, fail-closed tests and the docs/proposal.md update. Size L, risk medium because the image gains PHP and Composer and Composer reads untrusted manifests.

## Open issues
- The worker must pick the Composer version and read its checksum from the publisher's file; none was fetched or invented here. If no publisher checksum or signature is available, it should stop and ask a human.
- PHP comes from the base image's apt repository, which is not checksum-pinned per package. A maintainer may want to review this.
- Whether `require-dev` counts as direct is assumed to follow Composer's own `--direct` behaviour (included). Confirm if dev packages should be excluded.
- Sibling lts stages edit the same files (`scan`, `Dockerfile`, `lts_test.go`, `roles_test.go`, CAPTURE.md, docs/proposal.md), so merge conflicts are likely; serialising them would help.
