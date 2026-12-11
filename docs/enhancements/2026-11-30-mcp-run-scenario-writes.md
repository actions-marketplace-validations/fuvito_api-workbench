# Limit writes by MCP `run_scenario` (B-167)

**Status:** Phase 1 done, released in 0.20.0 (2026-11-30). Phase 2 has its own proposal: [files, destinations and process variables](2026-11-30-mcp-limits.md). Phase 3 is not designed.

## Summary

Through `clrsig mcp`, an AI agent's `conform` call is read-only unless writes are allowed twice and no project file forbids them. `run_scenario` has none of this: it sends whatever the scenario says, `DELETE` included, even for a project with `conform.readOnly: true`. An agent that can write files can write that scenario. **Proposal: give `run_scenario` the same write rule as `conform`.**

## Goals / non-goals

- **Goal:** by default, an MCP call cannot make Clear Signal send `POST`, `PUT`, `PATCH`, `DELETE` or any method other than `GET` and `HEAD`.
- **Goal:** one rule, one flag, one thing to explain for both tools.
- **Non-goal:** changing `clrsig run`, `bundle run` or the desktop app. A person starting a run is not limited.
- **Non-goal:** a sandbox. See "What this does not protect".

## Requirement review

- **Consistent** with the security rules of `CLAUDE.md` (warn before destructive requests; restrict what can be done).
- **No new dependency and no file format change.** No new project-file key.
- **A breaking change for MCP users:** a scenario that writes, including one that only signs in with `POST`, is refused until writes are allowed. It needs upgrade notes and a minor release. As of 2026-11-26 nobody was using the app, which makes now a cheap time.
- **Smaller alternative:** keep the behaviour and rely on the warning in the guide. Rejected: the agent, not the person, decides what is sent.

## Design

### The rule

A `run_scenario` call is **all or nothing**, decided **before anything is sent**:

1. Load the scenario and its `requestRef` files.
2. If every enabled step is `GET` or `HEAD`, run it, as today.
3. Otherwise run it only if **all** of these hold: the server was started with `--allow-writes`; the call has `allowWrites: true`; no applicable project file says `conform.readOnly: true`.
4. If not, send **nothing** and return an error that names each step that would write (label and method) and which condition is missing.

| Server has `--allow-writes` | Call has `allowWrites: true` | Project read-only | Scenario with only reads | Scenario with a write |
|---|---|---|---|---|
| no | no | any | runs | **refused** |
| no | yes | any | refused, as `conform` refuses the argument | refused |
| yes | no | any | runs | **refused** |
| yes | yes | yes | refused, as `conform` refuses the argument | refused |
| yes | yes | no | runs | runs |

**Why not send the reads and skip the writes?** Steps depend on each other. A skipped sign-in or create makes later steps fail for reasons that are not the API's, and an agent may report them as findings. A read that still runs could also be misread as the scenario having been tested.

**Why no exception for sign-in?** Clear Signal cannot tell a sign-in `POST` from any other. An exception by name or address would be a hole an agent could use.

**Disabled steps** do not count. Steps that `failPolicy` might skip **do** count: the decision must not depend on responses.

### Project files

As for `conform`: the file found from the folder the server started in (or named by `--config`), and the one found from the folder of **the scenario file**. For `run_scenario`, also the one beside the spec in use, when it is a local file. Any of them can forbid writes; one that cannot be read refuses them. `--no-config` ignores them all.

`conform.readOnly` is reused although its name says `conform`. A new key would be clearer, but older releases refuse a project file with an unknown key (see B-171). The guide must say that for MCP it covers both tools; it still does not affect `clrsig run`.

### Redirects and retries

No extra rule is needed for an allowed read: following a redirect, Go does not turn a `GET` or `HEAD` into a write. A retry repeats the same method. A test should prove both.

### Architecture

The question "which enabled steps would write?" belongs in `packages/core/scenario`, beside `ResolveRequestRefs`. `apps/cli/mcp.go` only applies the policy: `mcpWritePolicy` gets a check that takes several folders. The tool's input gains `allowWrites`, and its description tells the agent to ask the user before using it.

## What this does not protect

This stops accidental and unasked **writes through MCP**. It does not make an untrusted agent safe:

- **A `GET` can change data** on a badly designed API.
- **A read can leak secrets.** An agent can write a scenario that sends a value from your environment file, or from a process variable, in a `GET` to any address. Read-only does not stop this. It is the most serious gap left.
- **An agent with file or shell access** can edit a project file, run `clrsig run` itself, use another HTTP tool, or edit its own configuration. `--allow-writes` is only as safe as that configuration.

The guide must keep saying: give an agent only servers and credentials whose misuse you can afford.

## Phasing and acceptance criteria

| Phase | Delivers | Done when |
|---|---|---|
| 1 (this proposal) | The write rule | A test server receives **no request at all** for every refused row above, also when the write comes through a `requestRef` or is the last step. Allowed rows behave as today. The error names the writing steps and the missing condition |
| 2 (separate proposal) | Limit which files MCP tools read (scenario, environment, spec, `requestRef`) to the project, as the app does (B-064), and decide which hosts a run may send to | Designed first: it is what would reduce the secret leak above |
| 3 (separate proposal) | Treat text from a tested server in MCP replies as untrusted: mark it as data and limit its size | First list what a reply can quote |

Phases 2 and 3 are the other two parts of B-167. Phase 1 should not wait for them.

## Testing

Go tests in `apps/cli`, with a local server that counts requests: each row of the table; `requestRef`; disabled and `failPolicy: skip` steps; each project file location, an unreadable one and `--no-config`; redirects (301, 302, 303, 307, 308) after a `GET`; `conform` unchanged. Confirm that the tests fail without the change.

## Documentation impact

`docs/guides/cli/mcp.md` (warning box, options, tables), the command's help text, user guide (MCP and upgrade notes), release notes, a new `CS-RUN` row in `what-we-check.md`, engineering changelog, B-167 in the backlog (keep phases 2 and 3 open). Check the website and course for statements that `run_scenario` is not limited.

## Risks

- **Many real scenarios sign in with `POST`**, so users may add `--allow-writes` and leave it on, which also lets `conform` send writes when asked. The project's `readOnly: true` still forbids both, but then such a scenario cannot run through MCP at all.
- **An agent may set `allowWrites: true` on its own.** The flag, set by the person, is the real control.
- **False comfort:** "read-only" could be read as "safe". The wording must not suggest that.

## Open decisions

| # | Question | Recommendation |
|---|---|---|
| 1 | Refuse the whole scenario, or skip only the writes? | **Refuse the whole scenario** |
| 2 | One `--allow-writes` for both tools, or a separate flag for scenarios? | **One flag.** Simpler. A separate flag would let sign-in scenarios run without opening `conform`; add it only if users ask |
| 3 | Should `conform.readOnly: true` also bind MCP `run_scenario`? | **Yes.** A person who marks a project read-only will expect it |
| 4 | An exception for sign-in requests? | **No** |
| 5 | Ship phase 1 before designing phases 2 and 3? | **Yes** |

## Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-11-30 | Proposal asked for | Owner |
| 2026-11-30 | Accepted with all five recommendations under Open decisions. Building waits for the owner to ask | Owner |
| 2026-11-30 | Phase 1 asked for and built | Owner |
