---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The owner has already decided this change. The triage loop should tick every minute, make each decision from the in-memory mirror only, and move every live GitHub read and repo-lock wait into the job goroutines. It also needs a watchdog that logs overruns. The work spans internal/triage, internal/mirror, internal/controller, internal/config and the docs. The engineer is the only triage planner here, so it plans everything, and the engineer worker implements it.

## Routing
- triage:engineer: split the change into steps: the 1m interval default, tick-path reads served from the mirror, the live re-read and admission checks moved into the claimed job with their own timeout, the repo-lock work kept off the tick, the `loop.overrun` watchdog with a command-center indicator, and the optional SIGUSR1 goroutine dump. Also write the listed test plan, including a fake Reader that fails on any call during a tick.
- worker engineer: Go changes to the triage loop, mirror, scheduler and config defaults, plus their tests and the doc updates in docs/.

## Open issues
- The proposal also asks to update the defaults comment in .ard/config.yaml. Agents may not change that file, so the worker must leave it alone. A maintainer should change the triage default from 15m to 1m in that comment by hand. I routed the rest because this is a one-line comment edit, not a config change.
- Open lint issues 1104 and 1109 also touch internal/config. They may conflict with the defaults change in small ways.
- The SIGUSR1 dump is marked optional. The engineer may leave it to a follow-up issue if it makes the change too large.
