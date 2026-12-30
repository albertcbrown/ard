---
role: trufflehog-history
status: done
attempt: 1
---
# Possible URI credential in .ard/222/plan.md

Issue #1386, filed by the `trufflehog-history` scanner from `0df1513eb832a1243df2fc5ca4799e0345986b21`.

## Findings

<!-- ard:findings -->
- [ ] Possible URI credential in .ard/222/plan.md <!-- ard:fp=trufflehog:6b2d2d207f4f81e2 sev=high -->
<!-- /ard:findings -->

## Details

<details><summary>Possible URI credential in .ard/222/plan.md</summary>

trufflehog matched a value that looks like a credential (detector: `URI`). ard did not verify it and never stores or prints the value.

**Treat it as leaked.** Revoke or rotate it at the provider first. The value is in git history, possibly only on an unmerged branch ard fetched (it may not have reached main), so removing it from HEAD does not revoke it, and on a public repository it is already public.

**Do not add `ard:pending` to this issue before the credential is rotated.** Triage and worker agents would read the file that holds it.

What to do: 1. Rotate or revoke the credential at the provider. 2. Closing this issue does not remove the value from history; rotation is what makes that safe. Rewriting history is a separate decision for a maintainer. 3. This issue never closes itself: close it by hand once the credential is rotated. 4. For a false positive or a test fixture, add the fingerprint to `allow` or the path to `exclude-paths` (a reviewed PR), or close as not planned (it refiles after 90 days). 5. At 5 open issues the scanner does not run, so close handled ones by hand.

Not a secret? A maintainer adds the fingerprint below to `.ard/scanners/trufflehog-history/allow`, or a path pattern to `.ard/scanners/trufflehog-history/exclude-paths`, in a reviewed PR. Inline `trufflehog:ignore` comments are not honoured.

Fingerprint: `trufflehog:6b2d2d207f4f81e2`

Locations in history (file and line only; commits are not listed) (3):
- `.ard/222/plan.md` line 6
- `internal/initcmd/initcmd_test.go` line 417
- `internal/labels/labelsync/cmd_test.go` line 164

Files: `.ard/222/plan.md`, `internal/initcmd/initcmd_test.go`, `internal/labels/labelsync/cmd_test.go`

</details>

