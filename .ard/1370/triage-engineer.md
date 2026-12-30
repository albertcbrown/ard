---
role: engineer
status: done
attempt: 1
---
Binds the snapshot taker late in the status-summary loop, so it reads the taker at tick time, and skips with one log line when it is still nil. It also audits the other loops and adds a wiring-order test and a nil-taker test. Size S to M, risk low.

## Open issues
- Reordering construction is not an option, because the snapshot taker needs the controller, which is built from the registered loops; the plan uses late binding.
- Deployment checks (no summary loop errors in the serve log, summary section in the status issue) need a maintainer after release.
