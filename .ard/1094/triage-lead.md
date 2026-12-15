---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lts scanner reports that the docs site's pymdown-extensions lower bound (11.0.1) is three major versions behind the latest release (14.0). The change is confined to docs/site/requirements.txt and possibly mkdocs.yml, so only the engineer needs to plan it before the engineer worker does the upgrade.

## Routing
- triage:engineer: confirm that pymdown-extensions 14.x works with the pinned mkdocs 1.6.1 and mkdocs-material 9.8.2, check the breaking changes that affect the superfences custom fence in mkdocs.yml, and set the new lower bound and the docs build check.
- worker engineer: raise the bound in docs/site/requirements.txt, keep the security-advisory comments accurate, adjust mkdocs.yml if needed, and verify the site still builds. The worker has network access to install the new version.

## Open issues
- This is a major-version jump. If mkdocs-material 9.8.2 does not support pymdown-extensions 14, mkdocs-material may also need a bump, or the upgrade should stop at the highest compatible major version. The engineer should record which applies.
- Issues 1095 and 1096 also edit docs/site/requirements.txt, so the PRs may need a rebase if they land at the same time.
