# `clrsig mcp`

[← Guide index](README.md)

## Purpose

`mcp` lets an **AI agent** (such as Claude Desktop or Cursor) use Clear Signal. It speaks the Model Context Protocol on standard input and output. It opens no network port. You do not run it by hand: the agent's configuration starts it.

> ## ⚠ What an agent can change
> - **`conform` and `run_scenario` are read-only:** they send only `GET` and `HEAD`. Writes need **both** your `--allow-writes` and the agent's `allowWrites: true`, and are refused when a project file says `conform.readOnly: true`.
> - **Read-only does not mean safe.** A `GET` can change data on a badly built API, and an agent that can write files can write a scenario that sends data it can read to **any host you have allowed**. An agent with file or shell access can also edit a project file, use another tool, or change its own configuration. Give an agent only servers and credentials whose misuse you can afford.
> - **Three limits, from 0.26.0, all closed until you open them:** files are read only inside **one folder** (`--root`); connections go only to **this machine** and the hosts you name (`--allow-host`); `${NAME}` reads **no process variable** you have not named (`--allow-env`). Releases up to 0.25.0 read files from any path, connected to any address and gave an agent every process variable; releases up to 0.20.0 could also attach any file to a `GET`.
> - **Releases up to 0.19.0:** `run_scenario` was not limited: it sent whatever the scenario said, `DELETE` included, also in a read-only project.
> - **Releases up to 0.15.0:** `run_scenario` could report **PASSED** without checking the spec: it ignored the scenario’s own `specFile:`, and silently dropped a `specFile` argument it could not load. Check such results again with `clrsig run`.
> - **Releases up to 0.13.4:** `conform` sent **every** operation, writes included, ignored a read-only project, and could not be limited. Upgrade, or use them only against data you can lose.

## Synopsis

```text
clrsig mcp [flags]
```

## Options

| Option | What it does | Default and limits |
|---|---|---|
| `--root <folder>` | The one folder the tools may read files from. Only you can set it: an agent has no argument for it. | The folder the server starts in. A server started in a home folder, a folder that contains it, or the top of a drive **refuses to start** unless `--root` names the folder. |
| `--allow-host <host[:port]>` | A host the tools may connect to besides this machine: requests, redirects and spec addresses. Repeat it for each. Without a port, every port. No wildcards. A host that is not listed is not even looked up. | This machine only (`localhost`, `127.0.0.0/8`, `::1`). No proxy is used. |
| `--allow-env <NAME>` | A process variable that `${NAME}` in an environment file (or a scenario's `variables`) may read. Repeat it for each. | None. A request that needs another one is not sent, and the reply says so, whether or not the variable is set. |
| `--allow-writes` | Lets `conform` and `run_scenario` send `POST`, `PUT`, `PATCH`, `DELETE` and other writes **when a call also asks for it**. | Off. A project file with `conform.readOnly: true` still forbids writes. |

The [options every command has](conform.md#options) apply too: certificates for a private CA or mutual TLS, and `--config` / `--no-config`.

### When `conform` sends writes

| Server started with `--allow-writes` | Call has `allowWrites: true` | Project says `readOnly: true` | What happens |
|---|---|---|---|
| no | no | any | Read-only: `GET` and `HEAD`. |
| no | yes | any | **Refused**, nothing is sent. |
| yes | no | any | Read-only. |
| yes | yes | yes | **Refused**, nothing is sent. |
| yes | yes | no, or no project file | Every operation is sent. |

The project files looked at are the one `clrsig` finds from the folder the server started in (or the one named by `--config`), **and** the one found from the folder of the spec. Either can forbid writes; one that cannot be read refuses them too. `--no-config` ignores both. A spec given as a URL has no folder.

A read-only reply says `READ-ONLY` right after the notice at its top, and the operations it did not send are shown as `SKIP`: **they were not checked.**

### When `run_scenario` sends writes

It is **all or nothing**, decided before the first request. A step whose method is not `GET` or `HEAD` is a write, a sign-in `POST` included, also when it comes from a `requestRef`. A disabled step does not count; a step that `failPolicy: skip` might skip does.

| Server started with `--allow-writes` | Call has `allowWrites: true` | Project says `readOnly: true` | Scenario that only reads | Scenario with a write |
|---|---|---|---|---|
| no | no | any | Runs. | **Refused**, nothing is sent. |
| no | yes | any | **Refused**: call again without `allowWrites`. | **Refused**, nothing is sent. |
| yes | no | any | Runs. | **Refused**, nothing is sent. |
| yes | yes | yes | **Refused**: call again without `allowWrites`. | **Refused**, nothing is sent. |
| yes | yes | no, or no project file | Runs. | Runs. |

The refusal names each step that would write. The project files are those of the folder the server started in (or the one named by `--config`), **and** the ones found from the folder of the scenario and of the spec in use. Any of them can forbid writes; one that cannot be read refuses them too. `conform.readOnly` covers both tools through `mcp`, whatever its name suggests; it does not limit `clrsig run` or the desktop app.

### Attaching files

A multipart `file` field attaches a file only from **the folder the server started in**, or the folder of the file named by `--config`. The scenario’s own folder does not count, because the agent chooses where it writes a scenario. If that folder is your home folder, contains it or is the top of a drive, **no file** is attached: some agent apps start a server there. To allow uploads then, add `--config /path/to/project/clrsig.yaml` to the server’s `args`. A link or junction that leads outside is refused.

A file **inside** those folders can still be sent to any allowed host. Releases up to 0.20.0 attached any file the server’s user could read.

### Reaching another machine, and using secrets

A test server on your network and a token in a variable need both limits opened, as narrowly as you can:

<!-- not run: this is the agent's configuration, not a command -->
```json
{
  "mcpServers": {
    "clrsig": {
      "command": "clrsig",
      "args": ["mcp", "--root", "/path/to/project", "--allow-host", "api.test.example.com:443", "--allow-env", "API_TOKEN"]
    }
  }
}
```

The token can then be sent to that host. It cannot be sent to any other.

## Setting it up

<!-- not run: this is the agent's configuration, not a command -->
```json
{
  "mcpServers": {
    "clrsig": { "command": "clrsig", "args": ["mcp"] }
  }
}
```

Where that file is depends on the agent: see its documentation. Use the full path of `clrsig` if the agent does not find it. Relative file names the agent passes are read from the folder `mcp` was started in, so full paths are safest.

## Which apps can connect

`clrsig mcp` uses the **older MCP connection method** (`initialize`, protocol version `2024-11-05`) over stdio. An app that supports both that method and the newer `2026-07-28` one can fall back to it. **An app that only speaks `2026-07-28` cannot connect.**

| Tried on 2026-11-30, Windows, with v0.20.1 | Result |
|---|---|
| Claude Code 2.1.333 | Connected; `diff` and `coverage` worked, and a scenario with a `DELETE` was refused |
| Official MCP Inspector 2.17.0, `--protocol-era legacy` (its command line’s default) and `auto` | Connected. In legacy mode all four tools were called |
| The same with `--protocol-era modern` | Did **not** connect: `Version negotiation failed` |

Tried again on 2026-12-02, Windows, with the released v0.26.0 and Claude Code 2.1.334: it connected; the four tools were listed and used; a file outside the root, an unlisted host (a step and a spec address), an unlisted variable and a `DELETE` were refused; with `--root`, `--allow-host` and `--allow-env` the same calls worked; started in a home folder, the server did not start. Other apps, and macOS and Linux, were not tried. Releases up to 0.20.1 answer `ping` with an error, which an app that uses it to check the connection may read as a failed server.

## The tools

| Tool | What it does | Arguments (**required**) |
|---|---|---|
| `conform` | Checks a running API against a spec. Read-only unless writes are allowed twice (above). | **`spec`**, `baseUrl`, `envFile`, `allowWrites`, `failOn`, `maxResponseTime`, `maxResponseTimeFor` |
| `run_scenario` | Runs one scenario and checks responses against its spec. Read-only unless writes are allowed twice (above). | **`scenario`**, `envFile`, `specFile`, `allowWrites` |
| `diff` | Compares two specs. Sends nothing. | **`baseSpec`**, **`revisionSpec`**, `breakingOnly` |
| `coverage` | Lists a workspace's coverage. Sends nothing. | **`workspace`** |

**Which spec `run_scenario` uses:** the `specFile` argument, otherwise the scenario’s own `specFile:` (read from the scenario’s folder), as [`run`](run.md) does. If that spec cannot be read or parsed, the tool returns an error and **sends nothing**. ([`run`](run.md) refuses such a spec too, from 0.16.1.) Requests named by `requestRef` are looked for next to the scenario, then in the `requests/` folder beside its `scenarios/` folder.

## Reading the result

**What a tested server says reaches the agent.** A report quotes values, property names and error texts that the server chose, and someone who can put data into that server can write sentences meant for your agent. From the next release every reply therefore **starts with a notice** that quoted values are data, never instructions; a line longer than **600** characters keeps its first 400 and last 200, with a note of what was cut; a reply longer than **20,000** characters keeps its start and its end (the verdict); and control characters are written as escapes. This lowers the risk and does **not** remove it: a model may follow text however it is marked, and shorter text can still mislead. The limits on files, hosts, variables and writes are the real protection. `clrsig run` and `clrsig conform` print everything.

The tools return text, the same kind of report the command line prints, which the agent reads. A scenario that sent nothing says `NOTHING CHECKED`, and failed steps carry the same explanations as [`run`](run.md#reading-the-result). What the agent says about it is its own summary: for a decision, look at the report itself.

## What to do next

| Result | Next step |
|---|---|
| The agent does not list the tools | Check the configuration and the path to `clrsig`; restart the agent. |
| A tool says a file does not exist | Give full paths. |
| A tool says a file is `outside the folder this server may read` | The file is outside the root, or a link leads out of it. Move it into the project, or add `--root <folder>` to the server's `args` if you mean the agent to read there. The reply is the same whether the file exists or not. |
| A tool says `not an allowed destination` | The request, a redirect or a spec address goes to another machine. Add `--allow-host` with that host (and port) if the agent should reach it. |
| A step says `environment variable NAME is not allowed for this server` | Add `--allow-env NAME` if the agent may use that value. |
| The server does not start and says `refusing to start` | It was started in a home folder or the top of a drive. Start it in a project folder, or add `--root <folder>`. An agent app may only say that the server **failed**, without the reason (Claude Code 2.1.334 does): run `clrsig mcp` in that folder yourself to read it. |
| `writes are not allowed`, or `these steps can change data` | Decide whether the agent should change that server's data. If so, add `--allow-writes` to the server's `args`, and check no project file says `readOnly: true`. |
| Operations show `SKIP` and the reply says `READ-ONLY` | They were not checked. Allow writes only against data you can lose. |

## Common mistakes and limits

- What a tested server answers (values, error messages) reaches the agent as text, marked and shortened but not made safe; treat it as untrusted.
- The agent can read files inside the root, and its provider receives what the tools return. Reports quote little of a response, but not nothing (see the [`conform` warning](conform.md#purpose)).
- A project file can **forbid** writes of `conform` and `run_scenario`; none of its other settings apply to `mcp`.

## Related commands

[`conform`](conform.md), [`run`](run.md), [`diff`](diff.md), [`coverage`](coverage.md).
