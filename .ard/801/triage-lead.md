---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found three exported functions in internal/setupcmd that no test runs: Conversion.GoString, CreateApp and DefaultKeyPath. The fix only adds tests inside one package and changes no behaviour, so the engineer plan is the only triage needed.

## Routing
- triage:engineer: plan tests that call each function by name in internal/setupcmd. Plan the CreateApp test so it does no real network or GitHub calls.
- worker engineer: add the unit tests and run make lint test.

## Open issues
- CreateApp is a thin wrapper that builds zero-value dependencies, and with those it may call GitHub or start a listener. Its test must run offline. For example, it can hit an early error path, use an environment pointed at a local test server, or use dry-run if that is safe offline. If CreateApp cannot be exercised without the network, it may need a small refactor, such as an injectable default. The engineer plan should settle this.
- DefaultKeyPath depends on the home directory. A test can set HOME with t.Setenv.
