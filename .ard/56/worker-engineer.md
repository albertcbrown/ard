---
role: engineer
status: needs-human
attempt: 1
---
The plan requires the kimi credential variable to be read from the pinned 2.9.1 package, and not guessed. The package does not name a fixed one, so no code was changed.

## Open issues
- I fetched the 2.9.1 tarball and verified its sha512 against `KIMI_SHA512` in `deploy/agent/Dockerfile`. It matched. Nothing from it was committed.
- Confirmed in the bundle:
  - `-p` and `--output-format stream-json` exist.
  - `-m/--model` exists.
  - `--agent-file <path>` exists. It may be the way to pass a system prompt, but I did not confirm that.
  - `KIMI_LOOP_MAX_STEPS_PER_TURN` is the env turn cap.
  - `KIMI_CODE_HOME` is the config and data dir variable.
- Not established:
  - A fixed API-key variable. The CLI resolves a provider's key through `config.toml`, where the provider declares which env var holds it (`apiKeyEnv`) or an inline key. `KIMI_API_KEY` appears only as a provider-catalog default. Whether it works with no `config.toml` is unverified.
  - The stream-json event schema, which `Parse` and the fixtures depend on. The tarball has no sample.
- A human should decide how the container supplies the credential. Options: ship a `config.toml` in the agent image that declares `apiKeyEnv`, or confirm `KIMI_API_KEY` works without one. A real stream-json sample from #7's probe is also needed.
- The plan is about 1,500 changed lines and touches credential allow lists across many packages. I did not start it on an unverified variable name, because a wrong name would break every kimi job.
