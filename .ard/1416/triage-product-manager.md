---
role: product-manager
status: done
attempt: 1
---
Requires that a role needing an agent image, when none is configured, is reported and skipped instead of failing every pull request, and that the starter security reviewer builds once the image is set. The section lists eight numbered acceptance criteria. A self-contained base image for the starter is out of scope.

## Open issues
- Conflict with `.ard/VISION.md`, Principles (Fail closed): skipping the security reviewer lets pull requests merge without that review. The requirements follow the requested skip; a maintainer should confirm it, and the lead decides.
- The requirements depart from the request in two places: a `when:` rule is not offered as a fix because matching pull requests would still be affected, and messages omit the ard issue number.
- This repository's own copy of the security-review Dockerfile needs a maintainer to update it, so setting the image variable alone is not expected to fix it here.
- Pull requests already labelled as executor failures need a manual retry.
