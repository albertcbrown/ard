---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/testdata/80x24-help.golden"
    line: 7
    severity: info
    message: |
      At 80 columns the new detail-keys hint on the esc line is cut to "(detail…". The quit line is back and nothing is lost, but the detail keys are only readable at wider sizes.
---
The previous round's findings are fixed, and the page covers the issue's asks: URL, labels with ard: first, a cleaned and scrollable body, jobs newest first, and Body carried through the cache. No blocking findings.

## Checks
- Lint: not re-run this round. The earlier `make lint` run showed nothing on the changed files.
- Tests: `go test -cover ./internal/ui ./internal/snapshot ./internal/servecmd` passes (ui 93.4%, snapshot 94.3%, servecmd 82.3%). The added code is exercised by the new tests.

## Previous findings
- internal/ui/testdata/80x24-help.golden: resolved. The help text is shorter, and the 80x24 golden again ends with "q quit (asks)". The 120x40 glossary line is no longer removed.
- internal/ui/detail.go (narrow layout order): resolved. "What you should do" now comes right after "Why".
- internal/ui/detail.go (scroll clamp): resolved. detailScrollBy clamps to max(n-h, 0), using the same panelRows as the render.
- internal/ui/detail.go (header hint at 80 columns): resolved. The "(n of m)" position is kept and only the key hint is dropped.
