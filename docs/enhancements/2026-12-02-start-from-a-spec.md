# Start from a spec: a new workspace with its requests, environment and first scenarios

**Status:** Built. Phase 1 released in 0.27.0; phases 2 and 3 built 2026-12-02 (not released), at the owner's request without waiting for the new-user test

## Summary

A person with an OpenAPI spec and an empty folder can reach a working workspace today only by doing several things in order: create the workspace, import the spec (requests), make an environment, find out which values the requests need, and write scenarios by hand (or ask an AI assistant). On the CLI, `clrsig init --spec` and `clrsig generate` cover the project file, environments and requests; the desktop app has only "Import OpenAPI", which writes requests. **Nothing creates scenarios from a spec.**

**Proposal:** one action, **Start from a spec**, in the desktop app (and later the CLI): give it a spec, get a workspace that is ready for a first check. In two phases: **(1)** the project, an environment and the requests, as one step with a summary of what was made and what is still needed; **(2)** a few **read-only smoke scenarios** made from the spec's safe `GET` operations. Writes, deletes, sign-in and data that one step hands to the next are **not** generated; the page says so and points to the AI prompt for those.

## Goals / non-goals

- **Goal:** from "I have a spec" to a first Spec Conformance check and a first run of real scenarios in a few clicks, with an honest account of what was made and what is missing (a token, an id).
- **Goal:** nothing that sends a changing request is created or run by default.
- **Goal:** reuse what exists: the importer that makes request files, `scaffold` that makes the project and environment files, `conform` that already calls every operation from the spec.
- **Non-goal:** generating scenarios that create, change or delete data, or that sign in. Those need decisions about order, data and credentials that a spec does not give.
- **Non-goal:** a second way to import. "Import OpenAPI" stays as it is for adding a spec to an existing workspace.
- **Non-goal:** Contract Validation without a spec. This feature is for people who have one; it must not suggest that a spec is needed for Contract Validation.
- **Non-goal:** any change to a file format. The files made are the existing request, environment, scenario and project files.

## Requirement review

- **Consistent with `CLAUDE.md`:** the logic is Go in `packages/core` (one function the desktop service and, later, the CLI call); the frontend shows a form and a summary. No new dependency. Atomic writes, files only inside the chosen workspace, no secret written (credentials stay `${NAME}` references). A spec URL is fetched only when the user gives one, as "Import OpenAPI from URL" does today.
- **Both purposes stay equal.** Smoke scenarios made from a spec **do** check responses against it (`specFile:`), so they are Spec Conformance on the safe operations; run without a spec they would be Contract Validation. The page says how far this reaches: only `GET` operations that need no data we cannot invent, only what the scenarios assert, and consumer needs they do not cover are not protected.
- **Larger than it looks:** a core function plus a service, a page, and a new kind of generated file (scenarios). Scenarios are the new and risky part, so they are a second phase that can be dropped without losing the first. **Not a format change:** scenario files are written in the existing format; check `format-spec.md` for the assertion and `specFile` names while building.
- **Evidence it is needed:** weak by count (no users yet, 2026-11-26), strong by path: the first-steps work (B-190) and the new-user test are about this journey, and the CLI already has half of it. The test could show whether this matters before phase 2 is built.
- **A smaller alternative:** document the existing recipe (`init --spec`, `generate`, `conform`) as "Start from a spec" in the guide and the Workspace page, and build nothing. It costs nothing; it does not give the desktop user the result, and does not give scenarios.
- **What already exists (read 2026-12-02):** `clrsig init --spec <file>` writes `clrsig.yaml`, `environments/local.yaml` and `ci.yaml`, and lists the values the spec's requests need; `clrsig generate` writes one request file per operation; the desktop's Import OpenAPI writes request files grouped by tag, using `servers[0]` as the base address and `{{token}}` for bearer and OAuth2 schemes; `conform` calls every operation without any scenario.

## Design

### What the user sees

On the Workspace page of an empty workspace, and in the File menu: **Start from a spec…**

1. **Choose the spec:** a file or a web address. The page shows its title, version and operation count (parsed with the same parser as everything else) or what is wrong with it.
2. **Choose the server:** the spec's `servers` listed, the first selected, or typed. Only this one is written into the environment.
3. **Choose what to make** (all on by default except where noted): the project file; the `local` environment; the request files; **read-only smoke scenarios** (phase 2).
4. **Preview, then Create:** a list of what will be made and what exists (kept, never replaced, as `init` does). Nothing is written before Create.
5. **Summary:** what was made, **what you still need to give** (`{{token}}`, an id for `GET /users/{id}`), and two buttons: **Check Conformance** (read-only) and **Run the smoke scenarios**.

### What is made

| Item | From | Notes |
|---|---|---|
| Spec copy | the file or the downloaded document | in `specs/`, so the workspace does not depend on a path outside it; a URL is also kept as the source in the project file |
| `clrsig.yaml` | `scaffold.ProjectEntries` | `spec`, `environment`, `baseUrl`, `conform.readOnly: true` |
| `environments/local.yaml`, `ci.yaml` | `scaffold` | `baseUrl` from the chosen server; needed values listed as comments; secrets only as `${NAME}` references |
| `requests/<spec title>/<tag>/…` | the existing importer | unchanged behaviour |
| `scenarios/smoke/…` (phase 2) | see below | |

### Smoke scenarios (phase 2)

One scenario per tag (or one in all if no tags), each a list of steps, one per operation that is **all of**: `GET` (or `HEAD`); needs no path parameter and no required query parameter, or has an `example` or `default` for each; needs no request body; declares at least one `2xx` response. For each step: the request, an assertion on the status the spec declares, and `specFile:` so the response is checked against the spec.

Left out, and **listed in the summary with the reason** ("needs {id}", "writes data", "needs sign-in"): everything else. A secured operation is included only when the environment has a token value; otherwise it is listed as needing one. The scenarios are named and described as read-only smoke checks, not as a test suite.

### Architecture

- `packages/core/scaffold` (or a small new package next to it) gets `PlanFromSpec(options) Plan` and `Apply(plan)`; the plan is data (what will be made, kept, needed, left out) so the preview and the CLI show the same thing. It uses `openapi`, `scenario` and `serialization`; no dependency on Wails.
- `apps/desktop/wails`: a service method for the plan and one for create, restricted to the workspace folder.
- Frontend: a dialog or page using only the service. No logic about what is safe in React.
- CLI (later, by decision 5): `clrsig init --spec` grows the smoke scenarios behind an explicit flag (`--smoke`), using the same plan.

### Security

- Only writes under the workspace; never replaces an existing file; atomic writes.
- A scenario step is only a `GET`/`HEAD`; nothing in the plan can create a write step, and a test fails if one does.
- The summary and the scenario names say they send real requests to the chosen server; the first run goes through the same production-environment warning as any other.
- A spec fetched from a URL is untrusted data: parsed, never executed; its text shown in the preview is escaped like any other.

## Phasing and acceptance criteria

| Phase | Delivers | Done when |
|---|---|---|
| 1 | **Start from a spec…**: plan, preview, create, summary; project file, local and CI environments, requests, spec copy; buttons to Check Conformance | A spec in an empty folder gives a workspace that Check Conformance can run read-only without further setup; nothing existing is replaced; the needed values are listed; Playwright covers the flow at 900 × 600 |
| 2 | Read-only smoke scenarios and the "left out, and why" list | Every generated step is a `GET`/`HEAD` (test), the scenarios pass `clrsig validate --strict`, they run against the Conformance Server and the Demo server with the expected result, and the summary explains every operation left out |
| 3 | The same plan on the CLI (`init --spec … --smoke`) and in the CLI Command Builder | Desktop and CLI make identical files for the same spec (one test over both) |

Each phase can be released alone; phase 2 may be dropped if the new-user test shows phase 1 is enough.

## Testing

- **Go:** plan tests over several specs (the repository's examples, the demo and conformance specs, one with no `servers`, one with only secured operations, Swagger 2.0): what is made, kept, needed and left out; no write step can be generated (property-style over every operation of every test spec); existing files are never replaced; the generated scenarios parse and validate; running them against the local example servers gives the expected outcome.
- **Vitest / Playwright:** the dialog's steps with the test double, the preview before Create, the summary, at 900 × 600 and with the wider left bar.
- **The new-user test:** one task is added: "start from the demo spec".

## Documentation impact

User guide (a section "Start from a spec"), the Workspace page's "What do you want to do?" (a third choice only if decision 3 says so), `README-DEVELOPER.md`, engineering changelog, backlog. If scenarios are generated: a row in What We Check is **not** needed (no check changes), but the guide states plainly what the smoke scenarios do not cover. Tips and the course: later, with screenshots.

## Risks

- **False confidence.** A green smoke run of `GET`s says the read side works. The summary, the scenario descriptions and the guide say so in the same words, and name what is not covered.
- **A generated scenario that is wrong** (an example value that does not exist on the server) fails and looks like an API fault. The failure report already says what, where, why and how to fix; the scenarios carry a comment that the values are examples from the spec.
- **A real server gets requests nobody expected.** Mitigated by `GET`/`HEAD` only, the production warning, the preview, and the choice not to make scenarios.
- **Spec quality:** a spec with no `2xx`, no examples and path parameters everywhere yields few or no scenarios; the page says "0 of 40 operations are safe to check without data" rather than an empty result.
- **Two ways to do the first import** (this and "Import OpenAPI"): they share the importer, so file names and folders are the same.

## Open decisions

| # | Question | Recommendation |
|---|---|---|
| 1 | Build phase 1 first and decide on scenarios after the new-user test | **Yes** |
| 2 | Smoke scenarios are `GET`/`HEAD` only, never writes, never sign-in | **Yes** |
| 3 | Where it lives: on the Workspace page of an empty workspace and in the File menu | **Yes;** the "What do you want to do?" choices stay two |
| 4 | Copy the spec into `specs/` | **Yes** for a file; for a URL keep the address in the project file and also save the document |
| 5 | CLI parity (`init --spec --smoke`) | **Phase 3,** after the desktop version proves useful |
| 6 | One scenario per tag | **Yes,** one scenario for all operations when there are no tags |
| 7 | Include a secured `GET` only when the environment has a value for the token | **Yes;** otherwise listed as "needs sign-in" |

## Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-12-02 | Asked whether the product has spec onboarding (a workspace with all requests, and possibly scenarios); proposal requested | Owner |
| 2026-12-02 | "B-205": build it. Taken as the recommended answers: phase 1 only; smoke scenarios decided after the new-user test | Owner |
| 2026-12-02 | "B-205 and then the rest": build phases 2 and 3 now, not after the new-user test | Owner |
| 2026-12-02 | Phase 2 and 3 built with the recommended answers. Beyond the proposal: an operation is also left out when its response could not be matched to it in the spec (a server path the spec does not know, an example that leads to another path), or when an example reads as a variable or cannot go into a path; the first enum value counts as an example, as for request files; several `2xx` codes become one `matches` assertion. `init --smoke` makes the whole workspace (spec copy and requests too) and fetches a spec URL. "Run the smoke scenarios" runs only files made just then | Claude |
| 2026-12-02 | Built: Swagger 2.0 is refused with a pointer to Import OpenAPI (Check Conformance reads OpenAPI 3), request addresses are `{{baseUrl}}`, and the spec of an address is saved as a copy with the address (no password, no query) in a comment of `clrsig.yaml` | Claude |
