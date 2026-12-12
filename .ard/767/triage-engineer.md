---
role: engineer
status: done
attempt: 1
---
Adds a low-disk gate to the job pool: a new `disk` verdict, a hysteresis gate (pause below 2 GiB free, resume above 3 GiB) built on the existing hoststat probe, a 'Needs you' item, a status-issue comment through the effect layer, and a proposal update. The plan has eight steps with table tests using a fake probe. Size M to L, risk medium because the pool's Offer path is central.

## Open issues
- The hysteresis state lives in a new gate in internal/hoststat, separate from the sampler, so it also works under the k8s executor, where the sampler is not started. Under k8s only the controller's own volume is checked.
- The thresholds are constants, not configuration, as the issue fixes them.
- The worker should confirm that the changed paths are not in merge.protected_paths in .ard/config.yaml.
