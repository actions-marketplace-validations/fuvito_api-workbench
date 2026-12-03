# Coverage per environment (B-188 phase 3)

**Status:** Built 2026-12-02 (not released), all three phases, with the recommended answers to decisions 2 to 6; the owner chose to build instead of waiting.

## Summary

Phases 1 and 2 of [scenario run context](2026-11-30-scenario-run-context.md) keep scenario results apart per environment. Coverage does not. For every operation of a spec, the stored coverage keeps **one** last result, whatever environment ran it (CS-RUN-044). An operation that failed against `after` reads as **Passing** after a later run against `before`. The Contracts page and the Workspace page already say that Passing and Failing combine all environments, so nothing is hidden, but the number cannot answer "is it still failing in `after`?".

**Proposal:** store the last result of each operation **per environment**, in addition to today's single result, and let the Contracts page choose which one it shows. "All environments" means *failing if the latest result in any environment failed*, so a pass elsewhere never clears a failure.

## What is stored today (code read 2026-12-02)

| # | Fact | Where |
|---|---|---|
| 1 | One file per spec holds `specFile`, `exercised`, `totalOps`, run counts, `lastRunAt` and `operationResults`: a map from `METHOD path` to the last result (`lastPassed`, `lastRunAt`, times) | `packages/core/coverage/store.go` (`StoredCoverage`) |
| 2 | The file has **no `schemaVersion`** and no environment | same |
| 3 | The desktop app (`accumulateCoverage` in the Wails service), `clrsig run --workspace` and MCP all write it; the app, the CLI (`coverage quality`, reports) and MCP read it | `apps/desktop/wails/coverage_store.go`, `apps/cli/run.go` |
| 4 | Contracts, the Workspace page and the coverage reports (CSV, Markdown, HTML) show Passing and Failing from item 1 | `AccumulatedCoverageIO`, `coverageTotals` |

## Goals / non-goals

- A pass in one environment never makes a failure in another read as fixed.
- Old coverage files keep working with no step by the user; an older `clrsig` that reads a new file still works.
- The CLI, MCP and the app agree on the numbers.
- **Non-goals:** coverage *percent* per environment (an operation exercised anywhere is exercised); history of past results per operation; changing what counts as covered; the run log (phase 2 already did it).

## Requirement review

- **CLAUDE.md, file format contract:** a serialized change must update `format-spec.md` in the same commit, validate before use, preserve unknown fields and document migration. The design below is **additive**, so it needs a documented migration rule but no breaking schema step. The coverage file has no `schemaVersion` today; adding one is part of this work (see Open decisions, 4).
- **Version compatibility (owner's rule):** backward compatible by default. Additive fields satisfy it; a *new file per environment* would not (older readers would miss data).
- **Larger than it looks:** stored files read by the CLI and MCP, three report formats, two pages, the Go core and the Wails service; needs a release and a changelog note. This is why it is a proposal.
- **Smaller alternative:** keep the label and do nothing (no users yet; the label is true). Recommended for now.

## Design

### Stored data (option A, recommended)

Keep `operationResults` exactly as it is: the latest result of each operation across all environments, so older readers and today's numbers are unchanged. Add:

```json
"environments": {
  "after":  { "lastRunAt": "…", "operationResults": { "GET /users": { "lastPassed": false, "lastRunAt": "…" } } },
  "before": { "lastRunAt": "…", "operationResults": { "GET /users": { "lastPassed": true,  "lastRunAt": "…" } } }
}
```

The key is the environment identity the run log already uses (the environment file's name, or `none` for a run with no environment), so the app, the CLI (`--env`) and MCP agree. An unknown field is ignored by an older `clrsig`, as the format contract already requires.

### Reading

- **Per environment view:** Passing and Failing are computed from that environment's `operationResults` only.
- **All environments (the default):** an operation **fails** if its latest result in *any* environment failed; it **passes** only if every environment that ran it passed; "not run" if none did. A fully green row therefore means green everywhere it ran.
- **Old data (no `environments` yet):** counted in All environments from the single result; shown under "Earlier runs, environment not recorded" until each operation is run again. No guessing of an environment.

### User experience

- Contracts gets a small selector **Environment: All environments / after / before / …**, shown only when more than one environment has data. Without it nothing changes on screen.
- The note "Passing and Failing combine all environments" is replaced, in All, by the precise rule: "Failing if the latest run in any environment failed".
- Workspace page coverage line and the three report formats use the same All rule, and name the environment when one is selected (CSV gets an `environment` column).
- A missing spec is not involved: this is only about specs that scenarios name, as today.

### Architecture

The rule lives in `packages/core/coverage` (one function that turns a stored file and a selected environment into a `Report`); the app, CLI and MCP call it. No logic in the frontend. No new dependency.

### Option B (not recommended)

One coverage file per spec and environment. Simple to read, but it multiplies files, breaks the list view that reads one file per spec, and older versions would show only the files they know. Not additive.

## Phasing and acceptance criteria

| Phase | Delivers | Done when |
|---|---|---|
| 1 | Core: the stored field, writing it from the app, `run --workspace` and MCP, the All rule, a `schemaVersion` for the file, migration note | A failure in `after` followed by a pass in `before` reads **Failing** in All and in `after`, **Passing** in `before`; an old file reads as before; an older `clrsig` still opens a new file (test with a file that has the new field) |
| 2 | Contracts selector, Workspace line, reports (CSV, Markdown, HTML) and `coverage quality` | The same file gives the same numbers in the app, the CLI and every report; the page says the rule in words |
| 3 | `what-we-check.md`: CS-RUN-044 moves from **gap** to **fixed** with its evidence tests; user guide and `format-spec.md` | `doccheck` passes |

## Testing

Go tests with real files (no mocks): the two-environment scenario above; old file; file with an unknown field; two writers (app and CLI) updating different environments of one spec; atomic write kept. A browser test for the selector and the sentence; the report tests extended.

## Documentation impact

`format-spec.md` (coverage file: `environments`, `schemaVersion`), user guide (Contracts), `what-we-check.md` (CS-RUN-044), README only if a screenshot changes, engineering changelog, backlog (B-188).

## Risks

- A bigger file per spec (one map per environment); acceptable, still one file.
- Environment renamed or deleted: its old results stay under the old name until reset; "Reset data" clears all environments of the spec.
- Two writers at once: today's atomic write already makes the last writer win; per-environment keys make a lost update less likely, not impossible. Same as today.
- Migration is silent and one way in practice: a file written by the new version has data an older version ignores; the older version still shows its own single result, which is today's behaviour.

## Open decisions

| # | Question | Recommendation |
|---|---|---|
| 1 | Build it now? | **Wait.** Nobody uses the app yet (2026-11-26), and the label states the limit truthfully. Revisit after the new-user test, or together with B-205 if it touches coverage |
| 2 | What does "All environments" show? | **Failing if the latest result in any environment failed** (worst of); never "last result wins" |
| 3 | Storage | **Option A** (additive field in the same file) |
| 4 | Add `schemaVersion` to the coverage file now? | **Yes**, in the same change: it has none today and the contract requires one |
| 5 | Old data | Show it as "environment not recorded" and keep counting it in All; do not guess |
| 6 | Reports | Same rule as the page; the environment named when selected; CSV gets a column (a column is a format change: note it in the spec) |

## Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-12-02 | Proposal written, with a recommendation to wait | Claude, at the owner's request |
| 2026-12-02 | "B-205 and then the rest": build it | Owner |
| 2026-12-02 | Built. As built: the key is the environment file's path from the workspace root (two files of one name stay apart), `none`, or `bundle environment <name>`; a file with an unknown `schemaVersion` is neither read nor replaced; no per-environment option was added to `clrsig coverage` (its numbers follow the All rule); an earlier release recording into a new file drops `environments` (said in the Format Spec) | Claude |
