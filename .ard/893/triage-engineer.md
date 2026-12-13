---
role: engineer
status: done
attempt: 1
---
Makes `sha256` in a worker's `fetched:` entries optional and has the controller compute it from the landed file, failing closed on a mismatch. A malformed `fetched` entry gets one in-job retry with the parse error before the run fails, and the built-in worker prompt and the proposal document the format. Size M to L, risk medium.

## Open issues
- After merge a maintainer must copy the prompt change by hand into the protected live prompt under `.ard/workers/engineer/`.
- The retry is a second agent step inside the same job, not a new attempt. A per-job flag allows at most one, and it shares the job deadline and budget, so a run cannot loop; a human retry of a failed issue starts a new job with a fresh flag.
- A present but malformed `sha256` is still a parse error (retried once); only an absent value is computed. A maintainer may prefer to ignore any agent-supplied value instead.
