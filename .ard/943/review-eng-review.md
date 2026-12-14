---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "docs/site/command-center.md"
    line: 63
    severity: info
    message: |
      Per-view key details (for example `w`, `[`/`]`, `f`/`F`, `S`, `R`) are spelled out here although open issues (#872, #907) may change keys and the log viewer. Consider trimming them if those land first. Not blocking.
---
The change is docs only: a new command center page, a nav entry and short cross-links. The spot-checked claims match the code (the `--ui`/`--no-ui` flags and their mutual exclusion, the disk-gate 2/3 GiB hysteresis and the disk meter thresholds), and the link anchors exist. Approved.

## Checks
- Lint: no repository lint applies to markdown. I checked the link anchors (`configuration.md#keyboard`, `#display-time-zone`, `operations.md#kill-switch`) against the headings by hand.
- Diff coverage: skipped; the change adds no code.
- I did not run `mkdocs build`. I did not verify every UI key and layout claim line by line, only the flags, disk thresholds and anchors.
