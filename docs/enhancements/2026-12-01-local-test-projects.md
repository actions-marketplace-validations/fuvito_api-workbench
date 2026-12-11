# Local test projects: run `clrsig` examples from the app, in development runs

**Status:** In progress (accepted 2026-12-01; phase 1 built, in the 0.22.0 program but shown only in development runs; phases 2 to 4 open)

## Summary

The test servers in separate repositories, first [`api-workbench-sandbox`](https://github.com/fuvito/api-workbench-sandbox), run on the developer's own computer; they will not be deployed. The owner wants new menu entries, only in development runs, that **run the `clrsig` commands for these projects and show the results**, as a learning tool as well. They are not another kind of Dev Server.

**Proposal:** **Help → Local Test Projects → API Sandbox** opens a page with a list of ready examples. Picking one shows what it teaches and the exact command. **Run** starts the **real `clrsig`** and shows its output, its exit code and whether that matches what the sandbox expects. The examples come from the sandbox's own expectation files.

**Call it a command runner, not a simulator.** Nothing is imitated: output that is made up or rebuilt in the app could differ from the CLI, and would then teach something false.

## Goals / non-goals

- **Goal:** try every `clrsig` command the sandbox has an example for, without typing it or remembering paths.
- **Goal:** for each example, understand what is sent, what came back, and why the exit code is what it is.
- **Goal:** the projects stay independent. Their files are the one source of the examples.
- **Goal:** nothing appears in a built or released app.
- **Non-goal:** a simulator, or a second implementation of any command.
- **Non-goal:** a free terminal. Only listed examples run, and in the first version their arguments cannot be edited.
- **Non-goal:** the app starting the sandbox server or installing its tools.
- **Non-goal:** deploying, copying the sandbox into this repository, or building a mock server (`CLAUDE.md` §9).

## Requirement review

- **Telling development apart:** Wails 2.17.1 reports `dev` (`wails dev`), `debug` (`wails build -debug`) or `production` (`wails build`). Read in the Wails source; not tried.
- **“No feature flags”** (`CLAUDE.md` §6): accepted by the owner for this development tool (2026-12-01).
- **Architecture rules:** the frontend runs nothing and judges nothing; a Go service does. No HTTP, scenario or assertion logic is written again: `clrsig` does it. The core does not change.
- **No new dependency.** YAML reading is already in the project.
- **Larger than the first version of this proposal:** the app would run an outside program, which needs the safety rules below.
- **Not the CLI Command Builder:** that page builds a command for your own files and never runs it. This page runs fixed examples. They stay separate.
- **Who can learn with it:** only people who run the app with `wails dev` and have the sandbox. It does not teach users of released builds, or course students without this setup. Making it a product feature would be a different decision.
- **Smaller alternative:** a script or a document that lists the commands. It gives no explanation beside the result.

### What the sandbox has (read 2026-12-01)

| In `expectations/` | Count | Use here |
|---|---|---|
| `runs`: a command with `args`, expected `exit`, usually a `note`, often an `output` pattern | 132 (67 + 51 + 14) | **The first version's examples** |
| `cases`: one wrong response per operation, with its check ID | 99 | Later; the rules that judge them are code in `check_expectations.py` |
| `diffs`, `impacts` | 13, 4 | Later; the only examples of `impact` |
| `scenarios`, `sequences`, `probes`, `drift`, `coverage` | several | Later |

The 132 `runs` use: `conform` 64, `run` 26, `generate` 14, `validate` 12, `bundle` 4, `coverage` 3, `diff`, `import`, `init` and `request` 2 each, `config` 1. **Not covered:** `impact` (see `diffs` file), `mcp` (a server that talks over standard input; no single result to show) and `telemetry` (changes a setting of the user). So “all commands” means all with an example; `mcp` and `telemetry` would be explained, not run.

Many notes are short maintainer notes with version history (“v0.8.9: … it was PASSED, exit 0”). They are a start, not lesson text.

## Design

### Menu and page

Shown only when the build type is `dev`. **Dev Servers** is unchanged.

```
 Help
  ├ Dev Servers                 (built in; the app starts them)
  └ Local Test Projects         (development runs only; you start them)
       └ API Sandbox            opens the page below
```

```
 API Sandbox          ● Not running at http://127.0.0.1:8080 [Check again]  [How to start]
 clrsig: built from this repository (version …)            Sandbox folder: … [Choose…]
┌ Examples ─────────────┬──────────────────────────────────────────────────────────┐
│ Search…               │ conform-read-only                                        │
│ ▾ conform (64)        │ What it shows: only GET and HEAD are sent …              │
│     conform-read-only │ Command   clrsig conform … --read-only          [Copy]   │
│     conform-tags      │ [ Run ]  [ Stop ]                                        │
│ ▸ run (26)            │ Expected  exit 0, output with “33 passed … 32 skipped”   │
│ ▸ validate (12)       │ Got       exit 0   ✓ as expected      2.1 s              │
│ …                     │ Output    (as the CLI printed it)                        │
└───────────────────────┴──────────────────────────────────────────────────────────┘
```

- **The result of `clrsig` and the result of the lesson are shown apart.** An example may expect exit 1 or 2: a failing check can be the correct outcome. Exit codes are explained beside the number (0 passed, 1 a check failed, 2 the run could not happen).
- **“As expected”** means the exit code and, when given, the output patterns matched. It is less than `check_expectations.py` checks (findings, passed operations, time limits): where an example has such a condition that the app does not check, say **“partly checked”**. A pattern the app cannot read is **not checked**, never a pass.
- **How to start** shows `git clone`, `uv sync`, `uv run python -m app` with Copy buttons, and a link to the project's README.
- Runs one example at a time. No “run all” at first: the expectation script already does that.

### Which `clrsig` runs

**Default: built from this repository** when the page first needs it, so results show the code being developed. A choice **Installed `clrsig`** tries a released version. The page always shows which one and its version. The sandbox's expectations are written for one release, so a difference with unreleased code can be a regression **or** an intended change; the page must not say which.

### Architecture

A Go service in the desktop app: lists known projects, reads the examples, checks health, prepares the working copy, runs the program, compares the result. The frontend only displays. Every method refuses unless the build type is `dev`.

### Safety

- No shell: the program is started with an argument list. Only `clrsig` is ever started (and `go` to build it from this repository).
- Each run uses a **temporary copy** of the sandbox files (`{root}`, `{spec}`), removed afterwards, so examples such as `generate` never change the repository.
- `clrsig` gets a temporary home and settings folder, so the developer's history, coverage and telemetry setting are not touched. To be proven by a test for each place `clrsig` writes.
- The server address is fixed to loopback; `{base}` and `{fbase}` are filled by the app. An example that names another remote address is not run.
- **These rules protect against accidents, not against a harmful folder.** An argument can name an absolute path to write to; an environment or scenario file can read process variables (`${NAME}`), secrets included, and send them to a remote address, which the check of the arguments does not see. Only the developer's own copy is safe to choose.
- The examples file is data from a folder the developer chose, and its arguments can make `clrsig` write files or send requests. The full command is shown before **Run**; choose only your own copy.
- A time limit and **Stop** for every run; very large output is cut and said so. The app adds no secret and no admin token; output is shown as `clrsig` printed it, with its redaction.

## Phasing and acceptance criteria

| Phase | Repository | Delivers | Done when |
|---|---|---|---|
| 1 | api-workbench | Menu, page, health, how to start; run the `runs` examples with the safety rules | In `wails dev`, a `conform` and a `run` example give the same output and exit code as in a terminal. A `wails build` shows nothing and the service refuses. The sandbox repository is unchanged after runs |
| 2 | sandbox | Learner text: a title and a plain “what it shows” for each example, and an order to learn in | The expectation script still passes; a person can follow the first ten without reading code |
| 3 | both | `diffs` and `impacts`, then `cases` and `scenarios` | Each added kind says what the app does and does not check |
| 4 | sandbox | The sample workspace for the desktop pages (`specFile`, `clrsig.yaml`, ignored app files) and **Open its workspace** | `ok` scenarios are checked against the spec in the app and show in Contracts |

Phase 1 comes before the new-user test (owner). That test uses `wails build`, so the page is not visible to the tester.

The earlier finding stays for phase 4: most scenarios get their spec from `--spec`, so opened as a workspace they would run without a spec check. The command examples pass `--spec` themselves, so phases 1 to 3 do not need it.

## Testing

Go: the build-type refusal; reading the examples; placeholders; comparison (match, mismatch, unreadable pattern, conditions not checked); the working copy and settings isolation; no shell; time limit and stop; a stand-in program, not a real server. Vitest: menu by build type; page states. By hand: `wails dev` against the running sandbox, compared with a terminal; one `wails build`.

## Documentation impact

`README-DEVELOPER.md` and the engineering changelog. **Not** the user guide, website or course.

## Risks

- **A wrong green mark teaches something false.** Hence “partly checked” and “not checked”.
- The patterns are written for Python. Some may mean something else, or not work, in Go: check all of them in phase 1 and report the count.
- Examples that need a file the script generates (`{bigspec}`), or unset process variables, need handling or must show as not available.
- Some examples depend on state in the server (reset, counters); run alone they may differ. Find which in phase 1.
- Building `clrsig` needs the Go tools (present for `wails dev`) and takes time on first use.
- The examples' format is the sandbox's own and can change; an unknown key must not be ignored silently.

## Open decisions

| # | Question | Recommendation |
|---|---|---|
| 1 | Run the real `clrsig`, not a simulation? | **Yes** |
| 2 | Which `clrsig`? | **Built from this repository,** with the installed one as a choice |
| 3 | Editable arguments? | **Not at first.** Copy the command to a terminal to experiment |
| 4 | Should the app start the sandbox? | **No** |
| 5 | Which projects? | **The sandbox only** for now |

## Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-12-01 | No deployment; run the test servers locally. Wants menu links in development runs and clear run instructions | Owner |
| 2026-12-01 | Agreed to the menu, only in development runs, built before the new-user test. Wants the entries to run all possible CLI commands for these projects and show results, as a learning tool | Owner |
| 2026-12-01 | Accepted with the recommendations; start phase 1. “These new pages will be explanatory and CLI runners, not much logic, and good UI” | Owner |
| 2026-12-01 | Built as a full-window panel (like Help), not a tab, so tab and left-bar logic are unchanged and it opens without a workspace. Command explanations are `clrsig <command> --help` | Claude, in phase 1 |
| 2026-12-01 | Asked why not open the page to anyone. Not as built: unsafe for other people's folders, needs Go or an installed `clrsig` and a separately started project, and its examples are test fixtures. **Stays development-only.** A public version, if wanted, is a separate proposal (lessons shipped in the app, the built-in servers, a matching `clrsig` in the release, tighter limits, both purposes), after the new-user test | Owner |
