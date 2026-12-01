# A later pass must not hide an earlier failure (B-188)

**Status:** In progress (accepted 2026-11-30; phase 1 released in 0.20.2; phase 2 built, not released)

## Summary

In the desktop app, the Workspace page counts each scenario's **latest** run, whatever it ran against. A scenario that fails with environment `after` and passes with `before` reads as "none failed", although nothing was fixed. For Contract Validation, where the same scenarios run against several environments, this can give false confidence.

**Proposal: record what each run ran against, and keep one current result per scenario and environment.** A pass in one environment never replaces a failure in another.

## What happens today (code read 2026-11-30, nothing run in the app)

| # | Finding | Where |
|---|---|---|
| 1 | "N failed the last time" counts the latest run per scenario, across all environments | `DashboardService.lastRun` |
| 2 | A run log entry has no environment, starting step, seed or version of the scenario or spec | `history.ScenarioRunRecord` |
| 3 | The count reads only the newest 500 runs, so a failing scenario **drops out** after 500 later runs of others | `lastRun` calls `GetScenarioRunHistory(500)`. No code deletes scenario runs |
| 4 | A run that sends nothing is not logged, also one refused because its spec cannot be used. The earlier pass stays current | `RunScenario` |
| 5 | **Expanding an old Run Log row shows the step detail of the latest saved run** of that scenario. An old failed row can show passing steps | `ScenarioRunLog.RunRow` calls `loadScenarioResult(run.scenarioPath)` |
| 6 | **If the chosen environment file cannot be parsed, the run silently uses the workspace's active environment.** The run can pass against another system than the one chosen | `RunScenario`, `ParseEnvironmentFile` error ignored |
| 7 | Coverage "Passing / Failing" is the last result per operation, across environments. A later pass replaces a failure | `accumulateCoverage` |
| 8 | CLI runs are **not** in the run log. `clrsig run --workspace` does add to coverage | Only the app calls `RecordScenarioRun` |

Items 5 and 6 are bugs on their own. They are not in the backlog item.

## Goals / non-goals

- **Goal:** a pass in one environment, or of part of a scenario, never clears a failure elsewhere.
- **Goal:** a person can see what each run ran against.
- **Goal:** no secret, and nothing a secret could be guessed from, is added to the history database.
- **Non-goal:** claiming that a failure is hidden or unfixed. The app states what ran.
- **Non-goal:** warnings to dismiss, trend charts, CLI run history, CI retries, individual request history.

## Requirement review

- **Consistent** with `CLAUDE.md` §3: the rule for the current result belongs in the core, not in the frontend or the Wails service. §7: no secrets are added.
- **No new dependency.** No project file format changes. The history database gains columns; old rows stay readable, and older app versions name their columns, so they should still work with the new database (to be tested).
- **Larger than it looks:** database, core, app services and three screens. Coverage (item 7) is a second, separate store that the CLI and MCP also read.
- **Smaller alternative:** fix items 5 and 6 and add the environment name to each log row. This makes the hiding visible to a careful reader, but the Workspace page would still say "none failed".

## Design

### What a run records

| Field | Content |
|---|---|
| Environment | The one **actually used**: file path relative to the workspace and its name, or "No environment". An unsaved or temporary one is marked as such |
| Sent to | The distinct `scheme://host:port` of the requests sent. No user info, path or query. A host containing a known secret value is stored as `[redacted]` |
| Start | The first step run (0 = from the beginning), and whether the run was cancelled |
| Seed | Only when random values were used. The app already shows it. With the scenario it can reproduce generated values |
| Scenario and spec marks | See "Changed or not" |

**Never stored:** environment values, variable values, input values or any fingerprint of them.

"Sent to" matters because one environment file can be edited to point at another system. The app shows it; it does not group by it, since some APIs use a new address for every deployment.

### Changed or not

To say "the scenario changed since that run", store a keyed hash (HMAC-SHA256) of the scenario file, its referenced request files and the spec as loaded. The key is random, made once and kept in `~/.clrsig/`. A plain hash is not used: a scenario may contain a literal password, which could be guessed from it.

**Limit:** the key protects a copied database, not a person who can read the whole folder. That person can usually read the scenario files too.

### The current result

For each **scenario and environment**:

| Latest run | Effect on the current result |
|---|---|
| Full run, passed or failed | Replaces it. This is how a failure is cleared; it stays in the log |
| Run from a later step, or cancelled, with a failure | Replaces it with failed |
| Run from a later step, or cancelled, without a failure | Does **not** replace a failure. Shown as the latest partial run |
| Nothing sent | Never clears a failure. Recorded and shown as "Not run", with the reason |

A full run with a step disabled still counts as full. The "scenario changed" note is what shows it.

The current results are computed over **all** stored runs, which fixes item 3.

Runs recorded before this change form the group "Environment not recorded". A full run in a recorded environment does not clear them in the numbers; see open decision 3.

### What the user sees

- **Workspace, Last results:** one line per environment, for example "`after`: 5 scenarios, 1 failed" and "`before`: 6 scenarios, none failed", with the time of the latest run. No combined "none failed". A group whose environment file no longer exists stays, and says so.
- **Run Log:** each row shows the environment, and "from step N" or "cancelled" where true. Expanding shows **that run's** stored step summary. Full request and response detail is shown only for the latest run, labelled as such.
- **A note after a run,** neutral: "Passed in `before`. The last full run in `after` failed." Add "The scenario changed since then" when it did.
- **An environment that cannot be parsed** stops the run before anything is sent, with the file, the error and how to fix it.

### Architecture

A new function in the core takes run records and returns current results per scenario and environment. `history` stores the new fields. The Wails services pass the data through; the frontend only shows it.

Deleted and renamed scenarios: history is kept. Summaries count only scenarios that exist. A renamed scenario starts again, as today.

## What this does not solve

- Two different systems behind one environment file are one group. Only "Sent to" shows it.
- Coverage still mixes environments until phase 3.
- A weaker scenario that passes does clear a failure. The change is noted, not judged.
- CLI and CI runs do not appear.

## Phasing and acceptance criteria

| Phase | Delivers | Done when |
|---|---|---|
| 1 | The two bugs (items 5 and 6) | An old row never shows a newer run's steps. A broken environment file sends nothing (a test server counts no requests) |
| 2 | Recording, current results, Workspace and Run Log | Fail in `after` then pass in `before` still shows 1 failed in `after`. Also tested: partial, cancelled and not-sent runs, more than 500 runs, a database from the current release, and no secret value anywhere in the database file |
| 3 | Coverage per environment (not designed here) | Needs its own design: it changes stored files that the CLI and MCP read |

Phase 1 is small and can ship first. From phase 2 until phase 3, the Contracts page and the coverage line on the Workspace page must say that Passing and Failing combine all environments.

## Testing

Go tests for the core rule and database migration, with real local servers. Vitest for the three screens. A Playwright check of the two-environment case. Each bug test must fail without its fix.

## Documentation impact

User guide, `what-we-check.md` (items 1 and 3 to 7), engineering changelog, backlog and release notes. Check the screenshots, website and course.

## Risks

- **A busier Workspace page** with many environments. List groups with failures first.
- **Old failures that never clear,** for an environment no longer used. See open decision 4.
- **A stricter environment check** stops runs that pass today. They passed with a different environment than chosen.

## Open decisions

| # | Question | Recommendation |
|---|---|---|
| 1 | Group results by what? | **Environment file.** Not by host, which can change every deployment |
| 2 | A run from a later step that passes | **Does not clear a failure,** also when it started at the failed step: earlier steps may change the outcome |
| 3 | Runs from before this change | **Keep as "Environment not recorded"** until each scenario has a full run in any environment, then leave them only in the log. Guessing their environment would be wrong |
| 4 | An environment that is no longer used | **Show it, marked "file not found"** if deleted. No dismiss button now |
| 5 | Record "Sent to"? | **Yes,** host only |
| 6 | Keyed hash to detect changes | **Yes.** The alternative, file times, reports changes that did not happen |
| 7 | Coverage per environment | **Later (phase 3),** with the label until then |

On decision 3: this is the one place where a run in one environment removes an old result from the summary, because the old result's environment is unknown.

## Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-11-30 | B-188 is next; proposal written | Owner, Claude |
| 2026-11-30 | Accepted with all seven recommendations; start phase 1 | Owner |
| 2026-11-30 | Start phase 2 | Owner |
| 2026-11-30 | While building phase 2: the request that Cancel cuts off is not counted as a failure, or every cancel would make one. A run that sent nothing is logged with a fixed reason, because an error text can quote a file. Known secret values are also masked in logged step errors, labels and titles | Claude; confirmed by the owner |
