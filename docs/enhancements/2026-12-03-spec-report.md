# Spec report

**Status:** In progress: phases 1 and 2 built 2026-12-03, not released · Accepted 2026-12-03 · Backlog: B-220 · Planned for 0.28.3

## 1. Summary

Given a spec file or address, say everything Clear Signal can tell about the document: whether it loads, every error that keeps it from loading, and the warnings and inconsistencies in one that does. Today the answer is partial:

- `clrsig validate --spec` and **Spec health** (Check Conformance) run four checks (CS-SPEC-001, 002, 003, 005).
- A refused spec shows **one** error, the first, as a sentence from the OpenAPI library. Fixing a large spec means one run per fault.
- Of the examples and defaults that do not fit, only the first is named.
- There is nothing to save or hand to the people who own the spec.

## 2. Goals / non-goals

**Goals:** all problems in one run; the same for a refused spec as for one that loads; for each, what, where, why and how to fix; a report that can be saved and sent.

**Non-goals:** style rules (naming, descriptions, ordering) such as a Spectral ruleset; changing or repairing the spec; Swagger 2.0; checking a server (that is Spec Conformance's check, unchanged).

## 3. Requirement review

- **Fits** Spec Conformance: a spec with faults makes results against it unreliable. Contract Validation still needs no spec.
- **Architecture:** the logic goes in `packages/core/openapi` and `reporting`; CLI and app only show it. No new dependency, no change to request, scenario or environment files.
- **Smaller alternative:** only list all errors of a refused spec in `validate --spec` (phase 1). It removes the worst pain and is useful on its own.
- **Size:** phase 1 small to medium; all phases large.

## 4. Design

### User experience

- CLI: `clrsig validate --spec <file or address>` stays the command. It prints a verdict first (`loads` / `does not load`), then errors, warnings and notes, grouped by check, with a count. Long groups are shortened in text output; `--format json` holds everything.
- App: a **Spec report** panel opened from Spec health, and offered where a spec is refused (Check Conformance, scenario page), with **Download** (HTML or Markdown).

### Core

`openapi.Inspect(data, format) Report` returns `{loads, title, version, openapiVersion, issues[]}` and never fails for a faulty document, only for bytes it cannot read at all. It validates with the library's `EnableMultiError`, turns each error into an issue, and adds the existing lint findings. Loading for runs (`ParseBytes`) keeps its present rules, so nothing starts or stops loading.

Each error that refuses a spec gets one new ID (CS-SPEC-006, "the document breaks the OpenAPI rules"), unless it is one of the kinds that already has its own. The library's sentence is kept as the detail.

### Limits, to be said in the report

- A document that is not valid YAML or JSON, or has a `$ref` that cannot be resolved, stops at the first such fault.
- The library does not report more than one error in every part of a document, so "all" means all it can find in one pass. The report says so when the spec does not load.
- It is not a full linter; the report names the checks it ran.

### Security

A spec given as an address is fetched as `validate --spec` does today. Quoted values go through the existing redaction (`redact`), and addresses with passwords are masked. No server is opened.

### Formats

`--format json` for `--spec` gains fields; existing ones stay. The report JSON carries a `schemaVersion`.

## 5. Phasing and acceptance criteria

| Phase | Delivers | Done when |
|---|---|---|
| 1 | All errors and all example/default faults in `validate --spec`, text and JSON, also for refused specs | A spec with three independent faults lists three in one run; GitHub's published spec reports each wrong example or default, not one |
| 2 | Spec report panel and HTML/Markdown download in the app; `--format html\|markdown` | The same findings in CLI and app; a refused spec can be reported from where it was refused |
| 3 | Extra checks, each with a CS ID (candidates: unused components, response without a schema, secured operation without a declared 401/403). They are **possible problems**: they may or may not be errors | Each has a test and an entry in `what-we-check.md`; each is shown apart from errors and warnings, says that it may be intended, and never changes the verdict or the exit code, also with `--strict` |

## 6. Testing

Core tests with small faulty specs (one fault each, then several); a large real spec checked for time and output size; CLI tests for exit codes; component tests for the panel; one browser test.

## 7. Documentation impact

User guide, `docs/guides/cli/validate.md`, command help and catalog, `what-we-check.md`, release notes, engineering changelog. `format-spec.md` does not change.

## 8. Risks

- Library messages are technical and sometimes repeat one cause many times; grouping identical messages is needed, or a large spec gives thousands of lines.
- Continuing after an error can produce secondary errors the library's authors warn about; the report must not crash on them.
- Line numbers would help most; whether the library's origin tracking gives them for validation errors is not verified. Phase 1 reports the path inside the document.

## 9. Open decisions

None. See the decision log.

## 10. Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-12-03 | Add a spec report to the backlog; write this proposal | Owner |
| 2026-12-03 | Extend `validate --spec`; no new command | Owner |
| 2026-12-03 | Build in phases, the extra checks in phase 3, presented as things that may or may not be errors | Owner |
| 2026-12-03 | Keep today’s exit codes | Owner |
| 2026-12-03 | Try line numbers; drop them if they are not reliable | Owner |
| 2026-12-03 | 0.28.3 waits for the spec report | Owner |
