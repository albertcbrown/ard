---
role: lts
status: done
attempt: 1
---
# certifi 2026.10.18 → 2026.11.20 (docs/site/requirements.txt)

Issue #1095, filed by the `lts` scanner from `3312f20dbed62a43440fa50fa898a1336c3597d1`.

## Findings

<!-- ard:findings -->
- [ ] certifi 2026.10.18 → 2026.11.20 (docs/site/requirements.txt) <!-- ard:fp=outdated:pypi:docs/site:certifi sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>certifi 2026.10.18 → 2026.11.20 (docs/site/requirements.txt)</summary>

Direct dependency `certifi` is at `2026.10.18`; the latest release is `2026.11.20` (pypi, `docs/site/requirements.txt`).
There is no lockfile or == pin, so the current version is the lower bound of the declared range >=2026.10.18.


Files: `docs/site/requirements.txt`

</details>

