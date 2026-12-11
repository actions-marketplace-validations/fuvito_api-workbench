# Limit what the MCP tools can read and where they can send (B-167 phase 2)

**Status:** Done. Decision 6 (the early fix for item 1) is accepted, in the stricter form below; released in 0.20.1. **Phase 2a (`--root`), 2b (`--allow-env`) and 2c (`--allow-host`) accepted by the owner and built on 2026-12-02;** released in 0.26.0.

## Summary

After [phase 1](2026-11-30-mcp-run-scenario-writes.md), an AI agent cannot send writes through `clrsig mcp` unless allowed. It can still use an allowed read to take data off the machine. The tools accept any file path, use any `${NAME}` process variable, and send to any address.

**Proposal: the person who starts the server sets three limits: one folder for files, a list of destinations and a list of process variables.** The defaults are closed.

## What is possible today (code read 2026-11-30)

| # | How | Checked |
|---|---|---|
| 1 | A `GET` step with a multipart `file` field sends **any file** the server's user can read, to any address (CS-RUN-039) | Test: `TestMCPRunScenarioGetCanSendAnyFile_KnownGap` |
| 2 | An environment file the agent writes can use `${NAME}` for **any process variable** and put it in a request | By reading `variables/resolver.go` |
| 3 | `baseUrl`, step URLs and spec addresses may name **any host**. Downloading a spec is itself a request that can carry data | By reading `cli/mcp.go`, `fetchSpec` |
| 4 | `scenario`, `envFile`, `specFile`, `requestRef`, `spec`, `baseSpec`, `revisionSpec` and `workspace` accept any path. Parse errors may quote part of a file | Paths: by reading. What errors quote: **not checked** |
| 5 | `coverage` may rewrite old coverage files in the folder it is given | By reading `coverage.upgrade` |
| 6 | Client certificate and CA files come from `--client-cert`, `--client-key`, `--ca-cert` or `CLRSIG_*` variables, so an agent's call cannot choose them. The certificate is offered to any host that asks for one | By reading `cli/tlsflags.go` |

External `$ref`s in specs are already off (`openapi/parser.go`).

## Goals / non-goals

- **Goal:** with default settings, an MCP call cannot read a file outside the project, use a process variable, or send to another machine.
- **Goal:** only the server's startup settings can widen a limit.
- **Goal:** a refusal says what was refused, why, and which setting allows it, and never prints file content or a variable's value.
- **Non-goal:** changing `clrsig run`, `conform` on the command line, or the desktop app.
- **Non-goal:** a sandbox. See "What this does not protect".

## Requirement review

- **Consistent** with `CLAUDE.md` §7: restrict file operations to the selected project and explicitly authorized locations.
- **No new dependency and no file format change.**
- **Breaking for MCP users:** a remote API, a `${NAME}` secret or a server started outside the project each need setup. It needs a minor release and upgrade notes.
- **Larger than it looks:** files are read and requests are sent in several packages. A limit applied only to tool arguments would miss `requestRef`, multipart files, redirects and sign-in steps.
- **Smaller alternative:** only refuse multipart file fields through MCP. It closes item 1 and leaves 2 to 4, so it is a useful first phase but not enough.

## Design

### Settings

| Flag of `clrsig mcp` | Default | Meaning |
|---|---|---|
| `--root <folder>` | The folder the server starts in | Files are read and written only inside it |
| `--allow-host <host[:port]>` (repeatable) | This machine only (`localhost`, `127.0.0.0/8`, `::1`) | More destinations. Without a port, every port. No wildcards at first |
| `--allow-env <NAME>` (repeatable) | None | Process variables that `${NAME}` may read |

No project file, environment file or tool argument can widen these, because an agent can write them. A refusal tells the person which flag to add.

If the root is a home folder or the top of a drive, the server **refuses to start** unless `--root` names it explicitly. Some agent apps start servers there.

### Files

Every path is made absolute, links are followed, and the **real** location must be inside the root. This covers tool arguments, `requestRef`, `specFile`, multipart `file` fields, project files and the coverage folder. Reuse the check the desktop app has (B-064) by moving it into the core; the app's behaviour must not change.

A relative multipart path currently starts at the working folder. This proposal does not change that.

### Destinations

The check is made **where the connection is opened**, not by looking at the URL text, so that it covers redirects, retries, spec downloads and sign-in steps.

- Compare the host in the request with the list. For the default "this machine" rule, also require the resolved address to be a loopback address, and connect to the address that was checked, so that a name cannot change in between.
- An allowed host name is trusted as written, wherever it resolves.
- MCP uses **no proxy** for scenario and conformance requests today. Spec downloads use Go's default client, which obeys `HTTP_PROXY`. Under this proposal both use the same client without a proxy. Users who need a proxy would need a later, explicit flag.
- Only `http` and `https`.

### Process variables

`${NAME}` is replaced only for names in `--allow-env`. Any other behaves as **unset**: the request is not sent (CS-RUN-036). The message must say that the name is not allowed, which differs from not set, and must not reveal whether the variable exists.

Values written directly in an environment file inside the root can still be sent to an allowed host.

### Architecture

The core gets one small policy type (root, hosts, variable names) passed to file reading, the executor and the variable resolver. A nil policy means no limit, which is what the CLI and the app use. `apps/cli/mcp.go` only builds the policy from the flags. The dependency direction does not change.

A test must fail if a new file read or HTTP client is reachable from an MCP tool without the policy.

## What this does not protect

- **Allowed destinations.** An allowed host receives whatever the agent sends from inside the root. If it stores or shows requests, data can leave through it.
- **Everything inside the root,** including secrets stored there in plain text.
- **Replies.** Text from a tested server reaches the agent (phase 3).
- **An agent with file or shell access,** which can use other tools or change the server's startup settings.
- **A file that changes between the check and the read** by another program on the machine.

## Phasing and acceptance criteria

| Phase | Delivers | Done when |
|---|---|---|
| 2a | `--root` for every file, multipart included | Each way in, through a `..` path, an absolute path or a link, reads nothing and sends nothing. CS-RUN-039 closes |
| 2b | `--allow-env` | An unlisted variable's value never reaches a test server, a reply or an error |
| 2c | `--allow-host` | A test server on a host that is not allowed receives **no connection**, also through a redirect, a spec address and a sign-in step |

2a can ship alone, but **the secret leak is closed only when 2c is done**. Ship 2b and 2c together if possible, so users set up MCP once.

## Testing

Go tests with local servers that count connections, and temporary folders with files inside and outside the root. Include links and Windows paths (other drive letters, UNC paths, different letter case). Run the link tests on Linux in CI, because creating links on Windows may need extra rights. Confirm that each refusal test fails without the change. Check that `clrsig run` and the app behave as before.

## Documentation impact

`docs/guides/cli/mcp.md` (setup examples for a remote API), command help, user guide with upgrade notes, release notes, `what-we-check.md`, engineering changelog and backlog. Check the website and course.

## Risks

- **Setup friction** may lead users to set `--root` to a home folder or allow many hosts. The guide should show the narrowest example.
- **A missed way in** would give false comfort. This is why checks sit where files are opened and connections made.
- **Agent apps differ** in the folder they start a server in. Not yet tested with a real agent app; do that before release.

## Open decisions

| # | Question | Recommendation |
|---|---|---|
| 1 | Closed defaults, or off until the user turns them on? | **Closed.** Optional limits protect few people, and as of 2026-11-26 nobody was using the app |
| 2 | Destinations by default | **This machine only.** A private test network must be listed |
| 3 | Process variables | **None by default,** named one at a time |
| 4 | May a project file narrow the limits? | **Not in this phase.** Startup flags only |
| 5 | A switch that turns all limits off? | **No.** It would become the usual advice |
| 6 | Close CS-RUN-039 early, in a patch release? | **Yes:** through MCP, refuse a multipart `file` field whose real path is outside the folder the server started in or the scenario's project. Small, and it removes the most direct leak. It needs your go-ahead |
| 7 | Order | **2a, then 2b with 2c** |

## Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-11-30 | Proposal asked for | Owner |
| 2026-11-30 | Decision 6 accepted | Owner |
| 2026-12-02 | Phase 2a (`--root` for every file) accepted; built: `--root`, refusal to start in a broad folder, every tool path through the root, `os.Root` for files and folders (a Windows junction is refused). Spec addresses stay unlimited until 2c. | Owner |
| 2026-12-02 | 2b and 2c accepted with the recommended answers (closed defaults, this machine only, no variables, startup flags only, no off switch); built together. A name that is not allowed is refused without a lookup | Owner |
| 2026-11-30 | Built stricter than decision 6 was written: the scenario’s project does **not** count, because an agent chooses where a scenario (and a `clrsig.yaml`) is written. The folder of `--config` counts instead, and a start folder as broad as a home folder allows nothing. Confirmed by the owner | Claude, Owner |
