# Clear Signal

**Know when your APIs break their contracts.**

---

You depend on APIs, or you serve them to others. Two questions decide whether a change is safe:

- **Contract Validation:** can I still use these endpoints as I did before, and will my change break a consumer? You do not need a spec: write what you rely on as scenarios, and run them against a non-production environment.
- **Spec Conformance:** does the implementation behave as the OpenAPI spec says, with no drift? Not just HTTP 200, but the declared body, status codes and required fields.

Clear Signal answers both, for HTTP APIs (request and response), described by OpenAPI 3.0 or 3.1 where a spec is used. GraphQL, WebSocket and gRPC are not covered. A check is evidence about the calls it made, not proof that an API is correct.

---

## See it in action

![Clear Signal demo — scenario run and conformance check](docs/demo.gif)

```
$ clrsig conform openapi.yaml --base-url http://localhost:8080

Conformance: Petstore API v1.0.0
  PASS  GET    /pets          200  12ms
  PASS  POST   /pets          201   8ms
  FAIL  GET    /pets/{id}     200   6ms
        └─ response body does not match schema:
           missing required field "owner"
           "price" is "string", expected "number"
  PASS  DELETE /pets/{id}     204   3ms

FAILED  3 passed, 1 failed  (29ms)
Exit code: 1
```

One command. No test files to write. The spec is the source of truth.

---

## What Clear Signal does

**Contract Validation** — write multi-step workflows in plain YAML: log in → create → verify → delete. Assert what you rely on, for your own API or a third party’s. No spec is needed.

**Spec Conformance** — `clrsig conform` calls the operations of your OpenAPI spec and compares each response with it: missing fields, wrong types, undeclared status codes. A scenario that names a spec compares its responses too.

**Breaking change detection** — `clrsig diff v1.yaml v2.yaml` tells you exactly which changes will break clients before you ship.

**The Contracts page** — a live scorecard for every OpenAPI spec you test: per-operation coverage and last result, plus quality signals that show what you have *not* proven yet. [See below.](#the-contracts-page)

**Check Conformance, without a terminal** — pick an OpenAPI spec in the desktop app, press run, and see which operations match it and which do not. Read requests only by default. [See below.](#check-conformance-from-the-desktop)

**Know where to start, and how things stand** — the Workspace page opens with every workspace. It starts with **What do you want to do?** and says which environment is active and why, which specs your scenarios use and how well they are covered, the last results, and a short *Needs attention* list (an unset `${NAME}`, a missing spec or request file, a placeholder the environment does not define), each with how to fix it. [See below.](#the-workspace-page)

**Nothing left to guess** — [what we check, and what we do not](apps/desktop/wails/help/what-we-check.md): every failure Clear Signal reports, with an ID, an example and the test that proves it, and the failures it cannot catch yet.

**Impact analysis** — `clrsig impact v1.yaml v2.yaml scenarios/*.yaml` tells you which of your scenarios will stop passing when a spec change ships.

**Negative-path checks** — `clrsig conform --negative` also probes with missing required fields, wrong types, missing auth and missing parameters, to confirm the API rejects what the spec says it must reject.

**Start from a spec** — have an OpenAPI 3.0 or 3.1 spec and no workspace yet? File > Start from a Spec (or `clrsig init --smoke --spec …`) makes one: a request per operation, a read-only project file, environments and read-only smoke scenarios for the `GET` operations that need nothing the spec does not give, with a preview first and nothing sent to the API. A spec is not needed to check that what worked still works.

**AI-ready** — generate a whole test suite from an OpenAPI document with the built-in AI prompt and import it as a single bundle, or let an AI agent call `clrsig` directly through its MCP server (`clrsig mcp`).

**Coverage reporting** — see which operations have never been exercised, which have only been tested on the happy path, which error codes have never been triggered, and which secured routes have never been called with credentials. Export as CSV, Markdown, or HTML.

**Failures that say what to check** — for an unreachable server, a rejected sign-in, a request to wait, or a value an earlier step did not supply, you get what was observed and what to check next, with a stable ID and the raw error kept. Fixed rules, no AI.

**CI/CD enforcement** — JUnit output, non-zero exit codes, and a GitHub Action mean the same checks that run on your laptop block the pipeline on main. Add `--format html` for a self-contained report anyone can open from the build artifacts.

---

## The Contracts page

Passing tests tell you what works. The **Contracts** page tells you what you have never checked.

Every time a scenario runs against an OpenAPI spec, Clear Signal maps each request to the spec operation it exercised and records whether it passed. Those results accumulate across runs, so the page becomes a running picture of how well your tests cover the contract you declared.

![Contracts page — coverage per operation, with last result and last run time](docs/images/10-contracts-overview.png)

**One card per spec.** The sidebar lists every spec you have tested with its coverage percentage, operations covered, and passed/failed run counts. Green at 80% and above, amber at 40% and above, red below.

**Totals that cannot flatter you.** Four equal tiles at the top count *Covered* and *Not covered* operations, then *Passing* and *Failing* ones among the covered, each with its share of the spec. Full coverage with a failing operation shows up as exactly that, not as a green bar.

**Every operation, at a glance.** The main view lists each operation in the spec as *Covered* or *Not covered*, with the result of the most recent run that hit it. A failing operation (`PUT /users/{id}` above) stands out immediately, and so does one nobody has tested.

### Quality signals: what have you *not* proven?

A 100% coverage number can still hide a lot. Below the operation table, quality signals point at the gaps that coverage alone misses (`clrsig coverage quality` prints the same four):

| Signal | What it tells you |
|---|---|
| **Happy-path only** | Only 2xx responses have ever been observed. Nobody has tested what happens when it goes wrong. The app tags these rows **only 2xx seen**. |
| **Error responses never triggered** | The spec declares `400`, `404`, `409`… for this operation, but no run has ever produced them. Each missing code is listed. |
| **Secured — never tested with auth** | The spec says the operation needs credentials, yet every call so far was made without any. |
| **Never exercised** | No recorded run has reached this operation at all. In the app these are the **Not covered** rows of the table. |

![Quality signals — untriggered error codes, rows where only 2xx was seen, and untested auth](docs/images/11-contracts-quality-signals.png)

Each row names the operation and, for error gaps, the exact status codes to go and trigger. It works as a to-do list for your next scenario.

### Share it

**Export** produces a CSV, a Markdown report (paste it into a pull request or wiki), or a print-ready HTML report. Reports open with the same four totals as the page (Covered, Not covered, Passing, Failing), followed by the operation table and every quality gap. The command-line `coverage list` and `coverage quality` carry the same totals in text and JSON.

![Export menu — CSV, Markdown, HTML](docs/images/12-contracts-export-menu.png)

### Turn it on

Point a scenario at its spec and run it. Coverage accumulates automatically:

```yaml
schemaVersion: "1"
title: User lifecycle
specFile: ./openapi.yaml
```

The page refreshes after every run. The CLI reads the same data from the workspace:

```bash
clrsig run scenarios/user-lifecycle.yaml --spec openapi.yaml --workspace . --coverage
clrsig coverage list    --workspace .
clrsig coverage quality openapi.yaml --workspace .
```

Contracts data lives in your workspace, never in the cloud. **Reset data** clears a spec's history whenever you want a fresh baseline.

---

## Check conformance from the desktop

Spec Conformance does not need a terminal. The **Check Conformance** page (the shield in the left rail) calls every operation in an OpenAPI spec and checks each response against what the spec declares, using the same code and the same report as `clrsig conform`.

![Check Conformance — four totals and every operation with its violation](docs/images/15-conformance-results.png)

**Safe by default.** Only read requests (`GET`, `HEAD`) are sent. Writes are an explicit tick box that first says how many write requests it will send, and an address that is not on your computer needs a confirmation before anything is sent.

**Failures first, with the reason.** The four totals (*Covered*, *Not covered*, *Passing*, *Failing*, the same as Contracts) sit in a summary panel beside the report. The report opens with what broke the spec, and for each failing operation says what the spec expected, what the server sent, why that fails and what to change (for example, `"price" is text, the spec says number`). Passing operations follow, then anything that was not run. Options add tag and path filters, a request timeout, negative probes, and stop-on-first-failure. **Export report** saves HTML, JUnit, JSON or Markdown, and **Get CLI command** hands you the matching `clrsig conform` line for CI.

**Scenarios report it too.** A scenario that names its spec now says how many responses matched it, and lists the violations under the step that caused them.

![A scenario's result: 1 of 3 responses match the spec, with the violations per step](docs/images/16-scenario-spec-conformance.png)

**A server that is wrong on purpose.** *Help → Dev Servers → Start Conformance Server* starts a small API with its own spec, six of whose operations break it (a wrong type, a missing field, a wrong Content-Type, a missing header and an undeclared status), and opens a workspace ready to check, the same way the Demo Server does. It is the quickest way to see a conformance failure before you point the page at your own API.

---

## The Workspace page

When you open a workspace, the **Workspace** page (the first item in the left bar) shows what you can do and what state the workspace is in, so you do not have to find out by running something and watching it fail.

![The Workspace page: what needs attention, the specs in use and the active environment](docs/images/17-workspace-page.png)

- **What do you want to do?** offers the two purposes as equal cards: **Contract Validation** (no spec needed) opens your scenarios, or helps you create the first one, and **Spec Conformance** opens the Check Conformance page. Below them you can send a single request, and an empty workspace also offers an import. These buttons only open things: nothing is run, sent or imported until you do it there.
- **Needs attention** lists things that would make a run fail or mislead, each as *what, where, why, how to fix*, with a button that goes there: an environment value that refers to a process variable (`${NAME}`) that is not set, a placeholder a scenario uses but the selected environment does not define, a scenario that does not parse, a missing request or spec file. It informs; it never blocks a run.
- **Environment** shows which one is active and where that choice came from (remembered for this workspace, chosen this session, or none). Secret values are never shown, only whether they are set.
- **Specs** shows the spec files your scenarios name, whether each exists, and the four Contracts totals recorded for it. **Last results** shows the most recent scenario run.

The page only reads: it never changes a file, and it never fetches a URL.

---

## Why not just use Postman?

Postman tests what you explicitly assert. Clear Signal validates against the contract you already declared.

| | Clear Signal | Postman / Newman | Bruno | Schemathesis |
|---|:---:|:---:|:---:|:---:|
| No account required | ✓ | free tier | ✓ | ✓ |
| Local-first, file-based | ✓ | — | ✓ | ✓ |
| Git-diffable tests | ✓ | partial | ✓ | ✓ |
| Desktop GUI | ✓ | ✓ | ✓ | — |
| Multi-step scenarios | ✓ | ✓ | ✓ | — |
| OpenAPI response validation | ✓ | — | — | ✓ |
| Breaking change detection | ✓ | — | — | — |
| Operation coverage report | ✓ | — | — | partial |
| JUnit / CI output | ✓ | via Newman | ✓ | ✓ |

The closest alternative is Bruno: same local-first, git-native philosophy. Clear Signal adds Spec Conformance to the scenarios and assertions: it compares what your API really answers with what its spec declares.

**What about Dredd and Prism?** Focused OpenAPI validators exist. Dredd replays your spec's example requests and checks responses; Prism can mock a server or proxy requests and flag schema violations. If raw spec validation in CI is all you need, either works. Clear Signal goes further: multi-step scenarios let you test stateful flows (login → create → verify → delete) that single-request replayers cannot express, the coverage report shows which operations have never been exercised, `clrsig diff` flags breaking changes before you ship, and the desktop GUI makes all of it accessible without leaving the tool. If you are already happy with Dredd or Prism for smoke-testing, Clear Signal is the layer you add when "it validates" is no longer enough.

---

## How this differs from Pact and consumer-driven contract testing

Developers searching for "contract testing" tools will find Pact. Clear Signal solves a different problem.

**Consumer-driven contract testing (Pact)** is a collaboration protocol between microservices teams. The consumer team writes a contract describing what it expects from the provider, publishes it to a broker, and the provider's CI verifies it can satisfy every consumer's expectations. It is team-coordination tooling. It requires both sides to adopt the same framework and broker infrastructure. It works best when you own both the consumer and the provider.

**Clear Signal checks the running API itself, from either side.** For Contract Validation you write what you rely on, or what your consumers rely on, as scenarios and assertions. For Spec Conformance the OpenAPI document is the reference. There is no broker, and the other side adopts nothing. Clear Signal keeps no register of consumers: it protects the needs your scenarios and your spec describe.

| Question | Pact | Clear Signal |
|---|---|---|
| Where is the contract? | Written by the consumer team | Your scenarios and assertions, or an OpenAPI spec |
| What is validated? | Consumer expectations against the provider | A running API against your assertions, and against a spec when there is one |
| Requires both sides to adopt the tool? | Yes | No |
| Works with third-party or public APIs? | No | Yes, with or without their spec |
| Breaking change detection across versions? | Via pact-broker | `clrsig diff v1.yaml v2.yaml` |
| Works in CI without coordination? | Needs a shared broker | Single command, single spec file |

The two approaches are complementary, not competing. If you have a mature microservices estate with consumer-driven contracts in Pact, Clear Signal adds a second layer: it catches spec violations that no consumer has yet tested for, and it validates third-party and public APIs where you have no consumer contract at all.

---

## Install

### Desktop app

Download the latest release for your platform from [GitHub Releases](https://github.com/fuvito/api-workbench/releases/latest).

| Platform | Download |
|---|---|
| Windows | `clrsig-windows-amd64-setup.exe` |
| macOS (Apple Silicon) | `clrsig-darwin-arm64.zip` |
| macOS (Intel) | `clrsig-darwin-amd64.zip` |
| Linux (Ubuntu 22.04 or newer, Debian) | `clear-signal_<version>_amd64.deb` |
| Linux (other distributions) | `clear-signal-linux-amd64.tar.gz` |

> **Linux:** `sudo apt install ./clear-signal_<version>_amd64.deb` installs the app as `clear-signal` with the libraries it needs, adds it to the application launcher, and installs the command-line program `clrsig`; `sudo apt remove clear-signal` removes it. For other distributions, unpack `clear-signal-linux-amd64.tar.gz` and run `sh install.sh` (for you only, under `~/.local`, no `sudo`; `sh uninstall.sh` removes it). The plain executable is the file named `clrsig` in the release (`clrsig-linux-amd64` is the command-line program, see below): `chmod +x clrsig`, and install `libwebkit2gtk-4.1-0` first. Ubuntu 20.04 and older are not supported. The packages are not signed: check each against its `.sha256` file.

> **Signed downloads:** from v0.28.7 the macOS app and `clrsig` are signed and notarized by Apple, and from v0.28.8 the Windows installer, the portable app and `clrsig.exe` are signed (publisher *Fuat Yazar*). Older releases are not signed. macOS asks once for confirmation when a `clrsig` downloaded with a browser first starts. Windows SmartScreen may still warn about a file few people have downloaded yet: it shows the publisher, and **More info → Run anyway** continues.

### CLI only

```bash
# Homebrew (macOS / Linux)
brew tap fuvito/api-workbench https://github.com/fuvito/api-workbench
# the full name matters: Homebrew refuses a formula from a tap you have not trusted, and
# installing by full name trusts this one formula only
brew install fuvito/api-workbench/clrsig

# Scoop (Windows)
scoop bucket add clrsig https://github.com/fuvito/api-workbench
scoop install clrsig

# Docker
docker run --rm -v "$PWD:/workspace" ghcr.io/fuvito/api-workbench:latest \
  conform /workspace/openapi.yaml --base-url http://your-api
```

### GitHub Actions

```yaml
- uses: fuvito/api-workbench@v0.28.8
  with:
    command: conform
    spec: openapi.yaml
    base-url: http://localhost:8080
    format: junit
    output: test-results/conform.xml
```

---

## Try it in under two minutes

The repo includes a working demo server and a full example scenario set. Clone it and run:

```bash
git clone https://github.com/fuvito/api-workbench
cd api-workbench

# Start the included demo API server
go run ./examples/server &

# Validate every declared operation conforms to the spec
clrsig conform examples/server/openapi.yaml \
  --base-url http://localhost:8080 \
  --env examples/environments/demo-conform.yaml

# Run the multi-step scenario: login → create → fetch → delete
clrsig run examples/scenarios/user-lifecycle.yaml \
  --env examples/environments/local.yaml

# Detect a breaking change before it ships
clrsig diff examples/specs/users-api-v1.yaml \
  examples/specs/users-api-v2.yaml \
  --breaking-only
```

These three commands are run in CI on every push — they cannot silently rot.

---

## Workflow against your own API

```bash
# 1. Point at your spec
clrsig conform openapi.yaml --base-url http://localhost:8080

# 2. Generate a request file for every operation, then build scenarios from them
clrsig generate openapi.yaml --output requests/

# 3. Run the scenario with spec validation
clrsig run scenarios/user-lifecycle.yaml \
  --env environments/local.yaml \
  --spec openapi.yaml \
  --coverage

# 4. Catch a breaking change before it ships
clrsig diff openapi-v1.yaml openapi-v2.yaml --breaking-only
```

All commands exit `0` on pass, `1` on violations, `2` on config errors — ready to gate any CI pipeline.

---

## Scenarios are plain YAML

```yaml
schemaVersion: "1"
title: User lifecycle
specFile: ./openapi.yaml

steps:
  - label: Login
    request:
      method: POST
      url: "{{baseUrl}}/auth/login"
      body:
        type: json
        content: '{"username":"admin","password":"{{password}}"}'
    assertions:
      - { type: status, operator: eq, expected: 200 }
    extractions:
      - { name: token, source: jsonpath, path: $.token }

  - label: Create user
    request:
      method: POST
      url: "{{baseUrl}}/users"
      headers:
        - { name: Authorization, value: "Bearer {{token}}" }
    assertions:
      - { type: status,   operator: eq,       expected: 201 }
      - { type: jsonpath, path: $.id,          operator: ne, expected: "" }
      - { type: schema }   # validates full response body against openapi.yaml
```

Version-controlled. Reviewed in pull requests. Run identically on a laptop and in CI.

---

## Local-first. No account. No cloud.

API traffic stays on your machine. Project files are YAML you own and can commit to git. The desktop app and CLI share the same execution engine — there is no "sync" step, no cloud state, no account required to use any feature.

---

## Screenshots

| Request editor | Scenario results |
|---|---|
| ![Request editor](docs/images/04-response-viewer.png) | ![Scenario results](docs/images/07-scenario-result.png) |

| Contracts overview | Contracts quality signals |
|---|---|
| ![Contracts overview](docs/images/10-contracts-overview.png) | ![Contracts quality signals](docs/images/11-contracts-quality-signals.png) |

| Check Conformance | Scenario spec conformance |
|---|---|
| ![Check Conformance](docs/images/15-conformance-results.png) | ![Scenario spec conformance](docs/images/16-scenario-spec-conformance.png) |

**Workspace page**

![Workspace page](docs/images/17-workspace-page.png)

**A sidebar for every icon**

| Check Conformance | CLI Builder |
|---|---|
| ![Check Conformance with its sidebar](docs/images/18-conformance-sidebar.png) | ![CLI Command Builder with its sidebar](docs/images/19-cli-builder-sidebar.png) |

Light-theme versions of the Contracts, conformance, Workspace and sidebar images are in [`docs/images`](docs/images) (`*-light.png`).

---

## Contributing and developer docs

See [CONTRIBUTING.md](CONTRIBUTING.md) for how to report a problem (include the check ID from the report), propose a change and what a change must satisfy, and [README-DEVELOPER.md](README-DEVELOPER.md) for build instructions, project structure, test commands, architecture rules, and release procedures. Found a wrong or missing finding? [Open an issue](https://github.com/fuvito/api-workbench/issues/new/choose); in the app, **Copy as issue** on a finding writes most of it for you.

---

## License

[MIT](LICENSE)
