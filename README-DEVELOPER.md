# Clear Signal

**Developer guide.** For the product overview, screenshots and comparisons see [README.md](README.md).

**Contract Validation and Spec Conformance — with a full API development workbench.**

Clear Signal is an open-source, local-first desktop application that lets you verify APIs conform to their declared contracts (OpenAPI specifications, schema assertions, and response validation), detect breaking changes, and enforce conformance in CI/CD pipelines — all without a cloud account.

> **Status:** Phases 0–5 complete — public MVP. The desktop app, full HTTP client, workspace management, OpenAPI import, scenario engine + CLI, settings, timing breakdown, and cross-platform release workflow are all working. Current release: v0.6.0. Recent additions: the Check Conformance page and Conformance Server, more accurate response checks (status, Content-Type and declared headers, not only the body) with a plain-language *what / where / why / fix* for every failure, dynamic values and scenario variables, the CLI Command Builder, running scenarios from folders, `--report` / `--var` / markdown output, secret redaction in every report, the What We Check catalog, and the Workspace page (what needs attention before you run). Earlier: bundle import/export, the AI prompt in the Help panel, Contracts coverage with exports, `conform --negative`, `clrsig impact`, and an MCP server.

---

## Install the CLI

The `clrsig` CLI works independently of the desktop app.

### Homebrew (macOS / Linux)

```bash
brew tap fuvito/api-workbench https://github.com/fuvito/api-workbench
# the full name matters: Homebrew refuses a formula from a tap you have not trusted, and
# installing by full name trusts this one formula only
brew install fuvito/api-workbench/clrsig
```

### Scoop (Windows)

```powershell
scoop bucket add clrsig https://github.com/fuvito/api-workbench
scoop install clrsig
```

### Download a binary

Download the latest release from [GitHub Releases](https://github.com/fuvito/api-workbench/releases/latest):

| Platform | File |
|---|---|
| Linux (amd64) | `clrsig-linux-amd64` |
| macOS (Intel) | `clrsig-darwin-amd64.zip` |
| macOS (Apple Silicon) | `clrsig-darwin-arm64.zip` |
| Windows — installer | `clrsig-windows-amd64-setup.exe` — installs to Program Files, creates Start Menu and Desktop shortcuts |
| Windows — portable | `clrsig.exe` — run anywhere without installing |

> **Signing:** the macOS downloads are signed with a Developer ID certificate and notarized by Apple (from v0.28.7), and the Windows downloads are signed with Azure Artifact Signing (from v0.28.8-rc.1); both workflows fail the release rather than publish unsigned files. A `clrsig` downloaded with a browser still asks once on macOS. Windows SmartScreen may warn until the file has a download history. Older releases are unsigned (`xattr -d com.apple.quarantine <file>` lifts the macOS block). How it is set up: `docs/enhancements/2026-12-07-macos-signing.md` and `docs/enhancements/2026-12-08-windows-signing.md`.

### Docker

```bash
docker run --rm \
  -v "$PWD:/workspace" \
  ghcr.io/fuvito/api-workbench:latest \
  run /workspace/tests/my-scenario.yaml --env /workspace/environments/ci.yaml
```

### GitHub Actions

```yaml
- uses: fuvito/api-workbench@v0.28.7
  with:
    command: conform
    spec: openapi.yaml
    base-url: http://localhost:8080
    coverage: 'true'
```

See [`clrsig-action/README.md`](clrsig-action/README.md) for all commands, inputs, and examples.

---

## Tech Stack

| Layer | Technology |
|---|---|
| Core engine | Go 1.26 |
| Desktop | Wails v2 |
| Frontend | React 19 + TypeScript 7 + Vite 8 |
| UI | Tailwind CSS v4 + shadcn/ui |
| CLI | Cobra |
| Project files | YAML + JSON |
| API specification | OpenAPI 3.0 / 3.1 + Swagger 2.0 |
| History | SQLite |
| Package manager | pnpm 9 (frontend), Go workspace (backend) |

---

## Prerequisites

| Tool | Version |
|---|---|
| Go | 1.26+ |
| Node.js | 22+ |
| pnpm | 9+ |
| Wails CLI | v2.17.1 (`go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1`); the app is held at that version and `release.yml` pins it too |

Wails also requires a C compiler on the host. On Windows, [TDM-GCC](https://jmeubank.github.io/tdm-gcc/) or [MSYS2](https://www.msys2.org/) works. See the [Wails prerequisites guide](https://wails.io/docs/gettingstarted/installation) for platform-specific setup.

---

## Quick Start

```bash
git clone https://github.com/fuvito/api-workbench.git
cd api-workbench

# Install frontend dependencies
pnpm install --dir apps/desktop/frontend

# Launch the desktop app (dev mode with hot reload)
cd apps/desktop/wails
wails dev
```

The application opens automatically. Type a URL in the request bar and press **Send** or **Enter**.

### Run the example server locally

```bash
# In a separate terminal
cd examples/server
go run .
# Listening on :8080 — includes /health, /users CRUD, /auth/login, /protected
# GET and POST /users and /protected need the token that /auth/login returns
# POST /admin/reset restores the sample users
```

### Run a scenario with the CLI

```bash
cd apps/cli
go run . run ../../examples/scenarios/user-lifecycle.yaml --env ../../examples/environments/local.yaml
```

### Import an OpenAPI spec

Open the desktop app → open a workspace → click **Import OpenAPI** in the workspace panel → select `examples/server/openapi.yaml`. All operations are saved as individual request files and appear in the workspace tree.

---

## CLI Reference

The `clrsig` CLI exposes twelve commands: `run`, `conform`, `diff`, `impact`, `generate`, `request`, `validate`, `import`, `coverage`, `bundle`, `mcp` and `telemetry`. Report commands choose their output with `--format` and write to a file with `--output <file>` (parent folders are created); run `clrsig <command> --help` for the authoritative flag list.

| Format | Purpose | Commands |
|---|---|---|
| `text` (default) | Terminal / CI log; plain ASCII | all report commands |
| `json` | Machine-readable | `run`, `conform`, `diff`, `impact`, `validate`, `generate`, `request`, `coverage list\|quality`, `bundle run` |
| `junit` | CI test dashboards, PR annotation | `run`, `conform`, `diff`, `bundle run` |
| `html` | Human-readable, self-contained single file (inline CSS, light/dark, print-friendly) | `run`, `conform`, `diff`, `bundle run` |
| `markdown` | Pull-request comments and `$GITHUB_STEP_SUMMARY` | `run`, `conform`, `diff`, `bundle run` |
| `csv` / `markdown` / `html` | Contracts (accumulated coverage) reports, shared with the desktop Export menu | `coverage list`, `coverage quality` |

`--report format=file` (repeatable, validated before anything runs; `reports.go`) writes extra formats from the same run. Formats are opt-in; no command writes a file unless `--output` or `--report` is given. The exit code is independent of the format. Renderers live in `packages/core/reporting` (`html.go` builds one document model and renders it with `html/template`, so all untrusted text is escaped; extracted variable values are never included).

### `run` — execute scenarios

```bash
clrsig run <scenario-file-or-folder>... [flags]

  -e, --env <file>       Environment file (YAML or JSON)
  -s, --spec <file>      OpenAPI spec to validate responses against (relative to the current directory)
      --coverage         Report which spec operations the scenario exercised
  -w, --workspace <dir>  Accumulate coverage into this workspace (shown on the Contracts page)
  -f, --format           Output format: text (default), json, junit, html, markdown
  -o, --output <file>    Write report to file
      --report fmt=file  Also write a report in another format (repeatable)
      --var name=value   Set or override an environment variable (repeatable)
      --show-extracted   Show secret-looking extracted values (secrets are redacted by default)
      --timeout <ms>     Global step timeout (overrides per-step setting)
      --fail-fast        With several scenarios, stop after the first failure
      --no-recursive     With a folder, do not search its sub-folders
```

**Secrets and environment variables.** `${NAME}` in an environment value is expanded from the process environment by `variables.NewResolver` when a run starts (never at parse or save time, so a real secret is never written to disk); `$${NAME}` is a literal. `variables.MissingEnv` drives the one-per-variable warning, and `variables.SecretValues` feeds `scenario.Result.Secrets`, which `reporting` uses (`redact.go`) to replace secret values in every report; secret-looking extracted names (`IsSecretName`) are masked unless `--show-extracted` sets `Result.RevealExtracted`.

A folder runs every scenario in it and its sub-folders (`scenario.Discover` in `packages/core/scenario`). Files without a top-level `steps` key (environments, requests, specs) are skipped and listed on stderr; a file named on the command line is always a scenario. All scenarios are parsed before any request is sent: an unreadable one, or an empty folder, exits `2`. Several scenarios give one combined report (`reporting.TextMulti`, `JSONMulti`, `JUnitMulti`, `HTMLMulti`) and one exit code; coverage is merged per spec and `--workspace` accumulates per scenario. A single file keeps the original single-scenario report. Design: [`docs/enhancements/2026-11-17-run-scenarios-from-folders.md`](docs/enhancements/2026-11-17-run-scenarios-from-folders.md).

**Example — scenario with spec validation and coverage:**

```bash
clrsig run scenarios/user-lifecycle.yaml \
  --env environments/local.yaml \
  --spec openapi.yaml \
  --coverage
```

```
Scenario: User lifecycle
  PASS  Login  200  18ms
  PASS  Create user  201  4ms
  PASS  Fetch user  200  2ms
  PASS  Delete user  204  1ms

PASSED  4 passed, 0 failed, 0 skipped  (9/9 assertions passed)  25ms

Spec coverage: 4 / 8 operations (50%)

Covered:
  POST    /auth/login
  POST    /users
  DELETE  /users/{id}
  GET     /users/{id}

Not covered:
  GET     /health
  GET     /protected
  GET     /users
  PUT     /users/{id}
```

You can also embed the spec path in the scenario YAML with `specFile: ./openapi.yaml` so it loads automatically without the flag.

```bash
clrsig run scenarios --env environments/ci.yaml --format junit --output reports/all.xml
```

**Exit codes:** `0` = all passed · `1` = assertion failures · `2` = parse or config error (including an unreadable scenario or an empty folder)

---

### `conform` — run all spec operations against a live server

Generates a request for every operation declared in the spec, executes them, and validates each response against the spec's declared schema.

```bash
clrsig conform <spec-file-or-url> [flags]

  -b, --base-url <url>       Server to send requests to (overrides spec servers[0])
  -e, --env <file>           Environment file for variable resolution
      --tags <tag1,tag2>     Only run operations with these tags
      --paths </prefix>      Only run operations whose path starts with this prefix
      --coverage             Append coverage summary
      --negative             Also run negative probes: dropped required fields, wrong types,
                             missing auth, missing params
      --fail-fast            Stop after first violation
      --request-timeout <ms> Per-request timeout (default 10 000)
      --var name=value       Set or override an environment variable (repeatable)
      --report fmt=file      Also write a report in another format (repeatable)
  -f, --format               text (default), json, junit, html, markdown
  -o, --output <file>        Write report to file
```

```bash
# Run against the local example server
clrsig conform examples/server/openapi.yaml \
  --base-url http://localhost:8080 \
  --env examples/environments/demo-conform.yaml \
  --coverage

# Fetch the spec from a URL
clrsig conform https://petstore.swagger.io/v2/swagger.json \
  --base-url https://petstore.swagger.io/v2 \
  --env environments/petstore.yaml
```

**Exit codes:** `0` = all conformed · `1` = violations or execution failures · `2` = parse error

---

### `diff` — detect breaking changes between two specs

```bash
clrsig diff <base-spec> <revision-spec> [flags]

      --breaking-only    Only report breaking changes
      --fail-on <level>  breaking (default) | warning | info: how serious a change must be to fail
      --against <ref>    One spec file, compared with its version at this git ref (needs git)
      --report fmt=file  Also write a report in another format (repeatable)
  -f, --format           text (default), json, junit, html, markdown
  -o, --output <file>    Write report to file
```

`--fail-on` drives the exit code and the JUnit, HTML and Markdown verdicts (`openapi.FailOn`, `DiffJUnitOn`, `DiffHTMLOn`, `DiffMarkdown`); it cannot be combined with `--breaking-only`. `--against` runs `git rev-parse --show-toplevel` and `git show <ref>:<path>` next to the spec (`gitSpecAt` in `apps/cli/diff.go`) and turns the usual git failures (no git, not a repository, unknown ref, file absent at the ref) into explanatory errors.

```bash
clrsig diff openapi-v1.yaml openapi-v2.yaml
clrsig diff openapi-v1.yaml openapi-v2.yaml --breaking-only --format junit --output diff-report.xml
```

**Sample output** (v1 → v2: `POST /users` removed, `GET /users/{id}` added):

```
Spec diff: Users API v1.0.0 → v2.0.0
──────────────────────────────────────────────────
✗ [ERR] api removed without deprecation
✓ [INFO] endpoint added
──────────────────────────────────────────────────
Result: BREAKING CHANGES DETECTED (2 total changes)
```

**Exit codes:** `0` = no breaking changes · `1` = breaking changes found · `2` = parse error

**Integration test** — the diff check is exercised in-process in the example server test suite:

```bash
go test -v -run TestSpecDiff ./examples/server
```

---

### `import` — Postman / Insomnia to request files

```bash
clrsig import postman|insomnia <file> [-o requests] [--dry-run] [-f text|json]
```

Uses `importer.ParsePostmanCollection` / `ParseInsomniaExport` and `importer.Save`, the same function the desktop import calls (naming, folders, `-2`/`-3` suffixes, atomic writes). Exit `0` converted · `1` some requests not written · `2` unreadable or unsupported file.

---

### `generate` — write request files from a spec

```bash
clrsig generate <spec-file-or-url> [flags]

  -b, --base-url <url>   Override base URL from spec
  -o, --output <dir>     Output directory (default: ./<spec-title>/)
  -f, --format           text (default) or json
      --dry-run          Print what would be generated without writing files
```

```bash
clrsig generate openapi.yaml --output requests/
clrsig generate https://petstore.swagger.io/v2/swagger.json --dry-run
```

---

### `impact` — which scenarios will a spec change break?

```bash
clrsig impact <base-spec> <revision-spec> <scenario-file>... [flags]

  -f, --format           text (default) or json
  -o, --output <file>    Write report to file
```

Diffs the two specs, then reports every scenario step whose request matches a breaking change.

**Exit codes:** `0` = no scenario affected · `1` = at least one step affected · `2` = parse error

---

### `request` — execute a single request file

```bash
clrsig request <request-file> [flags]

  -e, --env <file>       Environment file
      --timeout <ms>     Request timeout
  -f, --format           text (default) or json
```

```bash
clrsig request requests/users/get-users.yaml --env environments/staging.yaml
```

---

### `validate` — check scenario files for errors without executing them

```bash
clrsig validate <scenario-file> [file2...] [flags]

  -f, --format   text (default) or json
  -o, --output   Write report to file
```

```bash
clrsig validate scenarios/*.yaml
```

---

### `coverage` — accumulated spec coverage for a workspace

```bash
clrsig coverage list    --workspace <dir> [--format text|json|csv|markdown|html] [--output <file>]
clrsig coverage quality <spec-file-or-url> --workspace <dir> [--format text|json|csv|markdown|html] [--output <file>] [--fail-on-gaps]
clrsig coverage reset   <spec-file-or-url> --workspace <dir>
```

`list` shows every spec with recorded runs; `quality` reports the four quality signals (never exercised, happy-path only, secured never authed, untested error paths); `reset` deletes a spec's accumulated data. `quality` reports gaps without failing; `--fail-on-gaps` makes it exit `1` when it finds one. The data is the same one the desktop Contracts page shows.

---

### `bundle` — run, validate, import and export single-file bundles

```bash
clrsig bundle run      <bundle-file> [--env <name> | --env-file <file>] [--spec <path-or-url>]
                       [--scenario <title-or-file>]... [-f text|json|junit|html] [-o <file>]
clrsig bundle validate <bundle-file> [--spec <path-or-url>]
clrsig bundle import   <bundle-file> --workspace <dir> [--on-conflict rename|skip|overwrite]
                       [--spec-file <path-or-url>] [--dry-run]
clrsig bundle export   --workspace <dir> [-o <file>] [--keep-secrets]
```

A bundle is one YAML/JSON document with environments, requests and scenarios (format: `apps/desktop/wails/help/format-spec.md`, "Bundle File"). `run` executes it without a workspace; `export` replaces secret values with `CHANGE_ME` unless `--keep-secrets` is given. Exit codes for `run`: `0` all passed · `1` a scenario failed · `2` invalid bundle.

---

### `mcp` — MCP tool server over stdio

```bash
clrsig mcp
```

Starts a Model Context Protocol server (newline-delimited JSON-RPC 2.0 on stdin/stdout) exposing four tools — `conform`, `run_scenario`, `diff` and `coverage` — so AI agents such as Claude Desktop or Cursor can call clrsig directly. It listens on no network port. The tools read files only inside one folder (`--root`), connect only to this machine and the hosts named with `--allow-host`, and read only the process variables named with `--allow-env`.

---

### `telemetry` — opt-in anonymous usage telemetry

```bash
clrsig telemetry status | enable | disable
```

Off by default. The desktop app exposes the same switch in Settings.

---

## CLI Command Builder

The desktop app has a **CLI Command Builder** page (Activity Rail → terminal icon, or the terminal button on a scenario) that builds, checks and explains a `clrsig` command. Design and decisions: [`docs/enhancements/2026-11-17-cli-command-builder.md`](docs/enhancements/2026-11-17-cli-command-builder.md).

- **`packages/core/clispec`** is the catalog: each command's inputs (kind, role, plain-language help, defaults, requirements), outputs and exit codes.
- **`packages/core/clibuild`** turns the user's choices into an argument vector plus renderings for bash, PowerShell and cmd, resolves paths against the run-from folder, opens the picked files with the real parsers, and returns messages, needed environment variables, suggested report names and an explanation. It never executes anything.
- **`apps/desktop/wails/cli_builder_service.go`** exposes both to the frontend; **`CliBuilderTab.tsx`** is the page.

**When you add, rename or remove a flag** on `run`, `conform`, `validate`, `diff`, `impact` or `coverage quality`, update `packages/core/clispec/catalog.go`. `TestCatalogMatchesCobra` (in `apps/cli`) compares the catalog with the real cobra command tree in both directions and fails CI on any difference. To cover another command, add its entry to the catalog: the test finds the real command by walking the command tree with the words of the entry's name, so a sub-command is named with its whole path (`coverage quality`), and `Build` writes one argument per word. Give the entry a `Section` (the heading the page and sidebar list it under), `Sends: true` if it sends requests (only those are checked for a `{{name}}` nothing defines), `FindsProblems: true` if finding mistakes in its files is its job (`validate`: a mistake is then a warning, not an error that blocks building), and `NeedsOneOf` when one of several inputs is required. A command that deletes, replaces or sends for real has a `Warning`, and an input that does so only when set (`generate --force`, `bundle import --on-conflict overwrite`) has `Warns` (and `WarnsOn` for one value); they are shown as warnings and never block building the command. A command the builder only explains (`mcp`, `telemetry`) is not an entry but a `Note` in `clispec.Notes()`, shown under *Also exists* with an example line that `TestCatalogNotesNameRealCommands` parses with the real command tree. A repeatable flag (`--var`, `--report`, `--scenario`) is `Deferred` until the builder can take several values. `TestCatalogExamplesAreAcceptedByTheCLI` parses each entry's examples with the real command tree. `TestBuilderCommandsRun` builds commands with the builder and executes them through the real command tree, including every report format.

Screenshots for the docs are generated with `pnpm test -- --grep @screenshot-cli` (in `apps/desktop/e2e`) into `docs/images/13-*` and `14-*` (and `19-*` with `@screenshot-workspace`). They use the **real** catalog, read from `apps/desktop/e2e/fixtures/cli-catalog.json`, which a Go test writes: after a catalog change run `UPDATE_CLI_FIXTURE=1 go test -run TestCliCatalogFixtureIsCurrent` in `apps/desktop/wails`; without that variable the test fails when the file is out of date.

---

## Local test projects (development runs only)

In `wails dev`, **Help → Local Test Projects → API Sandbox** lists the command examples of [`api-workbench-sandbox`](https://github.com/fuvito/api-workbench-sandbox) and runs the real `clrsig` for one at a time. A `wails build` (also `-debug`) has no menu entry, and the service refuses every call. These are not the Dev Servers: you start the sandbox yourself.

1. Once: clone the sandbox beside this repository. It needs [uv](https://docs.astral.sh/uv/).
2. In its folder: `uv sync`, then `uv run python -m app` (Ctrl+C stops it). Its README has the rest.
3. In the app: open the page and **Choose folder** (remembered in `~/.clrsig/local-projects.json`).

- `clrsig` is **built from this repository** on first use in each run of the app, so restart the app after changing the CLI. **Installed** uses the one on `PATH`. The sandbox's expectations are written for one release, so a difference with unreleased code is a regression or an intended change.
- Examples come from `expectations/*.yaml`, section `runs` (`sandbox_service.go`). Keys the app does not compare make the result **Partly checked**. Go cannot read a pattern with lookahead: **Not checked**. Examples needing `{bigspec}` cannot run here. The other sections are not shown yet.
- Each run uses a temporary copy of the sandbox (`.git` only for `--changed-against`) and its own home folder, without `ADMIN_TOKEN` and `CLRSIG_*`.
- Keep these pages explanatory and thin: they run and explain; they do not reimplement or judge beyond exit code, text patterns and time limit. Design: `docs/enhancements/2026-12-01-local-test-projects.md`.

## Desktop UI: the rail, tabs and the Workspace page

- **Rail and tabs** (`ActivityRail`, `lib/railIcons.ts`, `App.tsx`). Six icons (Workspace; then Requests, Scenarios, Check Conformance and Contracts; CLI Builder at the bottom), each with a sidebar. The rail shows names unless the user collapsed it (`ui.railExpanded` is off only when saved as `false`); it then has no tooltips, so tests find its buttons by `aria-label`. Every tab kind belongs to one icon (`iconForTab`); `railTab` in `App` is the icon whose sidebar shows and the only one lit. Switching tabs sets `railTab` and records the tab as that icon's last tab (`recordTab`, session only, in a ref); it never opens or closes the sidebar. A rail click (`handleRailTabClick`) shows the icon's sidebar and activates `tabToRestore` (the remembered tab if still open, else the icon's last open tab); with none, only the three singleton icons open their page. Clicking the lit icon collapses the sidebar. The sidebar has `data-testid="sidebar"`, and the three new panels `sidebar-workspace|conformance|cli` (`WorkspaceSidebarPanel`, `ConformanceSidebarPanel`, `CliBuilderSidebarPanel`; each is a picker or summary that drives its page. The Conformance and CLI pages take a request from the app (`ConformRequest`, the CLI `preset`) and report their selection back, so the sidebar can mark it). Design: `docs/enhancements/2026-11-21-rail-sidebars-and-last-tab.md` (B-081).
- **First steps** (`WorkspaceStart`, `handleStart` in `App.tsx`): the buttons at the top of the Workspace page only open things. They call `showRailIcon`, which unlike a rail click never hides the sidebar. The new-scenario name box, the template gallery and the import menu live inside the sidebars, so the app asks for them with a one-time `SidebarRequest` that whoever acts on it clears, so it is not repeated when the sidebar is shown again. Design: `docs/enhancements/2026-11-30-first-steps.md`.
- **Tabs and names.** A tab's icon (`TabBar.tsx`, `TAB_KIND_ICON`) is the icon of the rail item it belongs to; requests keep their method abbreviation. One name per feature everywhere (rail, tab, page, tests): *Check Conformance*, *CLI Command Builder*, *Contracts*, *Workspace*. `FindingView` is the one component that explains a violation (what, got, where, in the spec, why, fix); the Check Conformance page and the scenario result (`StepResultIO.specFindings`, from `conformance.Diagnose`) both use it.
- **Files and dev servers (desktop).** `ConformanceService` reads a spec or environment only inside the open workspace (`pathInside` in `helpers.go`, symlinks resolved; `workspaceinfo.within` does the same). The Demo and Conformance Servers are wrapped by `localOnlyMiddleware` (no CORS; loopback `Host` and same-origin `Origin` only). Temporary workspaces carry `.clrsig-owner`, refreshed by the copy of the app that opened them (`temp_workspace.go`); cleanup removes only folders nobody refreshed for 3 minutes.
- **Opening a workspace** (`onWorkspaceOpened` in `App.tsx`): the Workspace tab is created leftmost and stays active, the first request opens after it. Page tabs outlive a workspace, so "open the first request" ignores them.
- **Workspace page** (`WorkspaceTab`, `DashboardService`, `packages/core/workspaceinfo`). `workspaceinfo.Inspect` is pure Go, reads files with the same parsers as the runners and never writes; it returns counts, the environment's variables as set/unset (never a value), the specs scenarios name (URLs are never fetched) and the attention items. A placeholder counts as used only in what is sent (`scenario.StepTexts`, plus the request files a step points at). `DashboardService` adds the environment source, Contracts totals (looked up by the store's own key, `coverage.Key`), the last scenario run from the on-disk run log, and a "spec-failing" item. The page reads again on open, on tab activation, after a run and when the environment changes. Design: `docs/enhancements/2026-11-21-workspace-dashboard.md`.

---

## How Workspaces Work

Clear Signal organises requests as **plain YAML files on disk** — not in a proprietary binary format, not in a database. This means your collection is fully version-controllable with git, diffable in any editor, and portable across machines.

### Folder structure

```
my-workspace/
├── environments/
│   ├── local.yaml          # Environment variables for local development
│   └── staging.yaml
└── requests/
    ├── health-check.yaml   # Individual request files
    ├── auth/
    │   ├── login.yaml
    │   └── refresh-token.yaml
    └── users/
        ├── list-users.yaml
        └── create-user.yaml
```

- `environments/` — variable sets (base URL, auth tokens, etc.). Select the active environment from the top bar.
- `requests/` — one YAML file per request; subdirectories are folders in the sidebar tree.

### Name = filename

**The request's name is its filename.** When you save a request named `List Users`, it writes to `list-users.yaml`. Renaming the request (click the name in the header, type a new name, Ctrl+S) renames the file automatically — no separate "Save As" dialog, no filename-vs-name mismatch.

Uniqueness is enforced at save time: two requests in the same folder cannot share a name, because they would map to the same file. If a conflict is detected, an error is shown inline in the header and no file is written.

### Dirty state

An **amber dot** appears in the header whenever the current request has unsaved changes. The same dot appears on the file in the workspace sidebar. Navigating away (opening another file, clicking New Request, switching history) triggers a confirmation dialog with three choices: **Save & Continue**, **Discard**, or **Cancel**.

### File format

Each request file is human-readable YAML:

```yaml
schemaVersion: "1"
title: List Users
method: GET
url: "{{baseUrl}}/users"
headers:
  - name: Accept
    value: application/json
queryParams:
  - name: page
    value: "1"
```

You can edit these files directly in any text editor. `{{variable}}` references are resolved against the active environment at request time.

---

## Development

### The fast loop: run what your change can affect

```bash
python scripts/test_changed.py            # what changed since origin/main: committed, edited, new
python scripts/test_changed.py --list     # only print the plan
python scripts/test_changed.py --all      # everything: the gate before a push or a tag
```

It maps the changed files to the tests that read them (Go modules with Go's test cache, which skips a package whose code and imports did not change; the frontend type check and only the unit tests of changed files; the browser tests only when the frontend or its browser tests changed; document and script tests for documents, workflows and scripts; the package test where `dpkg-deb` and `desktop-file-validate` exist). A path it does not know is **reported, never ignored**. It is a fast loop, not the gate: CI on `main` and every release run everything, and `--all` is always right. The mapping is `plan_for` in `scripts/test_changed.py`, with its tests in `scripts/test_test_changed.py`; add a rule there when you add a kind of file that a test reads.

**CI starts only when asked** (since 2026-12-02): `gh workflow run CI --ref main`, `gh workflow run "Vulnerability scan" --ref main`; the same for the demo GIF job (`"Regenerate demo GIF"`) and for the sandbox's CI. Only the release starts by itself, from a tag. Use `python scripts/test_changed.py` while you work and `--all` before a push you care about. To turn automatic runs back on, restore the `push` and `pull_request` triggers (and the weekly and nightly schedules) in the four workflow files; backlog B-210.

In CI, the macOS leg of the Action self-test runs only when `action.yml`, `clrsig-action/action.yml`, `examples/` or `ci.yml` changed (the `changes` job), because macOS runners are scarce; when the change cannot be determined it runs.

### Run all Go tests

```bash
# Core packages — from the repo root
go test ./packages/core/...

# Integration tests — spins up an in-process httptest server, runs the
# user-lifecycle scenario, and verifies spec coverage (no external process needed)
go test -v -run TestScenarioCoverage ./examples/server
```

### Run frontend unit tests

```bash
cd apps/desktop/frontend
pnpm test
```

### Run E2E tests (Playwright, mocked frontend)

```bash
cd apps/desktop/e2e
pnpm install
npx playwright install chromium
pnpm test
```

### Run E2E smoke tests (against live `wails dev`)

```bash
# In one terminal: start the app
cd apps/desktop/wails && wails dev

# In another terminal
cd apps/desktop/e2e
E2E_SMOKE=1 pnpm test:smoke
```

### Build the desktop app (production binary)

```bash
cd apps/desktop/wails
wails build
# Binary: apps/desktop/wails/build/bin/clrsig.exe  (Windows)
#         apps/desktop/wails/build/bin/clrsig       (macOS / Linux)
```

### Regenerate TypeScript bindings

Bindings are generated automatically by `wails build` or `wails dev`. `wailsjs/go/models.ts` is gitignored. The per-service `wailsjs/go/main/*.js` and `*.d.ts` files **and `wailsjs/runtime/`** are tracked: the frontend imports them and CI builds the frontend before any `wails` command has run, so commit them whenever you add or change a bound Go method (run `wails generate module` in `apps/desktop/wails`). A new Go service also needs a stub in `apps/desktop/e2e/fixtures/mockBridge.ts`.

---

## Project Structure

```
api-workbench/
├── apps/
│   ├── desktop/
│   │   ├── frontend/       # React + TypeScript + Vite (pnpm workspace)
│   │   └── wails/          # Wails app, Go services (request, workspace, openapi, settings, bundle, help…)
│   │       └── help/       # user-guide.md, format-spec.md, ai-prompt.md (embedded in the app)
│   └── cli/                # Cobra CLI — run, conform, diff, impact, generate, request, validate,
│                           #   coverage, bundle, mcp, telemetry
│
├── packages/
│   └── core/               # Shared Go execution engine
│       ├── domain/         # Canonical domain types (Request, Response, Assertion, Settings…)
│       ├── executor/       # net/http executor with httptrace timing breakdown
│       ├── variables/      # {{variable}} interpolation and runtime resolver
│       ├── assertions/     # Assertion evaluation (status, header, jsonpath, schema)
│       ├── scenario/       # Multi-step scenario runner with FailPolicy and variable extraction
│       ├── openapi/        # OpenAPI 3.0/3.1 + Swagger 2.0 parser, generator, validator, diff
│       ├── clispec/        # Catalog of the clrsig CLI (commands, inputs, exit codes) — drives the CLI Command Builder
│       ├── clibuild/       # Builds, checks and explains a command line (paths, shell quoting, report names)
│       ├── conformance/    # Conformance runner — all spec operations, negative probes, violations
│       ├── application/    # Shared orchestration (RunConformance) used by the CLI, MCP server and desktop
│       ├── workspaceinfo/  # Reads a workspace folder: counts, environment, specs, attention items (Workspace page)
│       ├── coverage/       # Accumulated spec coverage store + quality signals
│       ├── bundle/         # Single-file bundles: parse, validate, import, export, run
│       ├── serialization/  # YAML/JSON round-trip for requests, environments, scenarios, bundles
│       ├── importer/       # Postman and Insomnia collection import
│       ├── reporting/      # Text, JSON, and JUnit report output for CLI
│       ├── telemetry/      # Opt-in anonymous usage counters
│       └── history/        # SQLite-backed request + conformance run history
│
├── examples/
│   ├── server/             # Local Go HTTP server for end-to-end testing
│   │   └── openapi.yaml    # OpenAPI 3.0.3 spec for the example server
│   ├── environments/       # Sample environments (local.yaml, demo-conform.yaml)
│   ├── specs/              # users-api-v1/v2.yaml for the diff demo
│   └── scenarios/          # Sample scenarios (user-lifecycle.yaml and error-path examples)
│
├── clrsig-action/          # GitHub Action docs (the root action.yml is what users reference)
├── Dockerfile              # CLI image published to ghcr.io on release
├── docs/                   # Developer documents by folder (see docs/README.md); screenshots in docs/images
├── .github/
│   └── workflows/
│       ├── ci.yml          # Push/PR: core tests → integration tests → CLI + desktop build
│       ├── release.yml     # Tag push: cross-platform builds → GitHub Release
│       └── demo.yml        # Regenerates docs/demo.gif when the tape or CLI changes
├── go.work                 # Go workspace (ties core + cli + desktop + examples/server)
├── pnpm-workspace.yaml
└── CLAUDE.md               # Engineering rules and changelog
```

### Architecture rule

The GUI and CLI must never implement their own HTTP execution, assertion, or scenario logic. Both call the same packages in `packages/core`. See [CLAUDE.md](CLAUDE.md) for the full engineering contract.

---

## Pre-release Checklist

Run these before tagging a release. All commands from the repo root unless noted.

```bash
# 0 — formatting (CI fails on any difference)
test -z "$(gofmt -l $(git ls-files '*.go'))"

# 1 — Go core tests (also run apps/cli, apps/desktop/wails and examples/server)
go test ./packages/core/...

# 2 — CLI builds
go build -o /tmp/clrsig-check ./apps/cli/...

# 3 — Frontend type check
cd apps/desktop/frontend && npx tsc --noEmit -p tsconfig.app.json

# 4 — Frontend unit tests
pnpm test

# 5 — E2E screenshot tests (also regenerates docs/images/)
cd apps/desktop/e2e && npx playwright test --grep "@screenshot"
```

Then verify manually:

- [ ] Version bumped in `apps/desktop/wails/help/changelog.md` and `apps/desktop/wails/help/user-guide.md`
- [ ] Release notes entry added at the top of `help/changelog.md`
- [ ] Screenshots in `docs/images/` look correct in the README (the screenshot suites rewrite them)
- [ ] `docs/process/release-process.md` section 2 and 4 walked through (CI green on the exact commit you tag, Docker `--version`, the tap bump commit)

---

## Releasing

Releases are fully automated via GitHub Actions. To cut a new release:

```bash
# Tag the commit you want to ship (semantic versioning)
git tag v0.4.0
git push origin v0.4.0
```

Pushing a `v*` tag triggers the release workflow, which:
1. Builds the desktop app for **Windows** (amd64 installer + portable exe), **macOS** (arm64 + amd64), and **Linux** (amd64)
2. Cross-compiles the **CLI** for all three platforms
3. Publishes the **Docker** image to ghcr.io
4. Creates a **GitHub Release** with all binaries attached
5. Bumps the Homebrew formula and Scoop manifest (a follow-up `chore: bump tap` commit lands on `main`)

Bump the version first (see the checklist above), and `git pull` before pushing: CI bots also commit to `main` (demo GIF, tap bump).

Pre-release builds (tags containing `-`, e.g. `v0.2.0-beta.1`) are automatically marked as pre-release on GitHub.

---

## Roadmap

| Phase | Focus | Status |
|---|---|---|
| 0 | Engineering foundation — monorepo, Wails app, domain models, HTTP executor | **Complete** |
| 1 | HTTP execution — all body types, auth, error handling, request history | **Complete** |
| 2 | Workspace and API client — collections, environments, restart-safe config | **Complete** |
| 3 | Scenario engine + CLI — multi-step flows, variable extraction, assertions, text/JSON reports | **Complete** |
| 4 | OpenAPI integration — import specs, generate collections, validate responses | **Complete** |
| 5 | Public MVP — settings, timing breakdown, cross-platform release workflow, examples | **Complete** |

**MVP complete.** A developer can import an OpenAPI specification, explore and execute generated requests in the desktop app, inspect detailed timing breakdowns (DNS / Connect / TLS / TTFB / Transfer), create a multi-step scenario, save it as YAML or JSON, and run it through the CLI and GitHub Actions.

---

## Contributing

The project is in early development. Contributions, feedback, and issue reports are welcome.

Please read [CLAUDE.md](CLAUDE.md) before contributing — it describes the architecture rules, coding standards, and what is explicitly out of scope.

---

## License

[MIT](LICENSE)
