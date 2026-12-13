---
role: engineer
status: done
attempt: 1
---
Adds a small unit test, `TestShortSec`, to the timefmt package's existing test file. It checks the method's seconds-precision clock output for a named zone and for the zero zone. Size S, risk low.

## Open issues
- Issues 840 and 841 probably edit the same test file, so whichever pull request lands later may need a rebase.
