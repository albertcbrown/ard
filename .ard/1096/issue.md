---
role: lts
status: done
attempt: 1
---
# idna 3.15 → 3.22 (docs/site/requirements.txt)

Issue #1096, filed by the `lts` scanner from `3312f20dbed62a43440fa50fa898a1336c3597d1`.

## Findings

<!-- ard:findings -->
- [ ] idna 3.15 → 3.22 (docs/site/requirements.txt) <!-- ard:fp=outdated:pypi:docs/site:idna sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>idna 3.15 → 3.22 (docs/site/requirements.txt)</summary>

Direct dependency `idna` is at `3.15`; the latest release is `3.22` (pypi, `docs/site/requirements.txt`).
There is no lockfile or == pin, so the current version is the lower bound of the declared range >=3.15.


Files: `docs/site/requirements.txt`

</details>

