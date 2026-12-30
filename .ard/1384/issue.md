---
role: trufflehog
status: done
attempt: 1
---
# Possible URI credential in .ard/222/plan.md

Issue #1384, filed by the `trufflehog` scanner from `c673d5386a378cfa214964b2270cc4ee3d306122`.

## Findings

<!-- ard:findings -->
- [ ] Possible URI credential in .ard/222/plan.md <!-- ard:fp=trufflehog:6b2d2d207f4f81e2 sev=high -->
<!-- /ard:findings -->

## Details

<details><summary>Possible URI credential in .ard/222/plan.md</summary>

trufflehog matched a value that looks like a credential (detector: `URI`). ard did not verify it and never stores or prints the value.

**Treat it as leaked.** Revoke or rotate it at the provider first. Deleting the line does not revoke it: the value stays in git history, and on a public repository it is already public.

**Do not add `ard:pending` to this issue before the credential is rotated.** Triage and worker agents would read the file that holds it.

What to do: 1. Rotate or revoke the credential at the provider. 2. Remove the value from HEAD in a PR. The issue closes itself on the next run (within 24 hours) once the value is gone from HEAD; that means gone from HEAD, not rotated. 3. Do not close this issue as completed while the value is still at HEAD: the next run refiles it. 4. For a false positive or a test fixture, add the fingerprint to `allow` or the path to `exclude-paths` (a reviewed PR), or close as not planned (it refiles after 90 days). 5. At 5 open issues the scanner does not run, so close fixed ones by hand once the value is gone. 6. Git history is not scanned or rewritten; rotation is what makes that safe.

Not a secret? A maintainer adds the fingerprint below to `.ard/scanners/trufflehog/allow`, or a path pattern to `.ard/scanners/trufflehog/exclude-paths`, in a reviewed PR. Inline `trufflehog:ignore` comments are not honoured.

Fingerprint: `trufflehog:6b2d2d207f4f81e2`

Locations at the scanned commit (1):
- `.ard/222/plan.md` line 6

Files: `.ard/222/plan.md`

</details>

