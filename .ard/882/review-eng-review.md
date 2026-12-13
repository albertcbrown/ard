---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/roles/scanners/lts/cargodeps.jq"
    line: 52
    severity: medium
    blocking: true
    message: |
      For 0.x requirements, `current` is taken from the wrong Cargo.lock entry when the lock holds several 0.x versions of the crate.
      The filter compares only the major (`sv[0] == $maj`), so requirement "0.7" with lock entries rand 0.7.3 and 0.8.5 yields current 0.8.5 (I ran it). The finding then reports the wrong "current" in its title, and can miss a real update (e.g. 0.7.3 -> 0.7.4 is hidden if 0.8.5 is newer than latest-in-series). Multiple 0.x versions of one crate in a lock are common (rand, syn, etc.).
      Fix: when the requirement's major is 0, also match the minor (and for 0.0.x the patch), i.e. prefer lock versions that satisfy the first comparator under Cargo's caret rule. Add a golden case with a lock holding two 0.x versions.
  - file: "internal/roles/scanners/lts/cargodeps.jq"
    line: 54
    severity: low
    message: |
      When no lock entry matches the requirement's major, the fallback `elif ($vs | length) > 0 then $vs` silently uses an unrelated version as current. Falling back to the requirement text would be more faithful to the plan ("else the requirement").
---
The Cargo stage follows plan.md and its tests pass, but current-version selection from Cargo.lock is wrong for 0.x crates when the lock has several 0.x versions, so this needs changes.

## Checks
- Lint: no repository lint entry point was run; `go test ./internal/roles/ -run 'Lts|Roles'` passes (jq and yq installed).
- Diff coverage: the fail-closed paths (404, 500, curl failure, bad JSON, bad TOML, alternate registry, bad name, missing yq) and the workspace, skip and dedupe cases are all tested. There is no test for multiple 0.x lock entries, which is the bug above.
- Fixtures: CAPTURE.md has rows and regen.sh has a loop for every crate fixture. The index publishes no checksum, which CAPTURE.md says; I could not verify the fixture contents against the live index. The fetch is not offline-only, but I did not fetch.
- Plan steps 1-7 are present; docs/proposal.md is updated. No `.ard/` files were touched.
