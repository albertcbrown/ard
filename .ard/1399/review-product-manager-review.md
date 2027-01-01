---
role: product-manager-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "go.mod"
    line: 5
    severity: medium
    message: |
      AC1 cannot verify: it takes a new scan to show that CVE-2026-97048 is no longer reported, and the worker did not run govulncheck.
      The change pins the fixed release named in the issue (1.27.5) here and in the Go image pins. A human should run govulncheck with Go 1.27.5, or check the next cve scan, and confirm that GO-2026-7037 is gone. The image digest also could not be checked from the code: confirm it is the index digest of golang:1.27.5-trixie. The worker reports looking it up but not cross-checking it against the official-images file.
  - file: "internal/roles/scanners/cve/Dockerfile"
    line: 7
    severity: low
    message: |
      The comment now says the 1.27.5 digest was verified on 2026-11-23, but that date belongs to the old 1.27.4 pin.
      A maintainer checking where the pin came from would be misled. Update the date on line 6 to the day of the new lookup. The docs, missing-tests and error-codes Dockerfiles carry the same old date.
---
Approved: the Go pins move to 1.27.5, the fixed release the issue names, and I found no work outside that upgrade. Whether a scan stops reporting the advisory still needs a human or scanner check.

## Acceptance criteria
- AC1 cannot verify: a scan should no longer report CVE-2026-97048 in stdlib. go.mod (line 5) and the Go image pins use 1.27.5, but no scan was run.

The plan has no Requirements section, so the criterion comes from the issue body: its findings checklist, where a box is ticked when a scan no longer reports the finding.
