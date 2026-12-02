# CLI Command Builder: the other commands

**Status:** Accepted (2026-12-01). Batch 1 built, not yet released; batches 2 and 3 open.

## Summary

The CLI Command Builder builds, checks and explains three commands: `run`, `conform` and `diff`. `clrsig` has fourteen. The builder's own proposal chose those three as "the CI core" and left the rest for a phase 3 that was never built (backlog B-015). The owner asked for the other commands (2026-12-01), as the focus after release 0.22.0.

**Proposal:** add the commands in three batches, each its own release, starting with the three that are CI gates: **`validate`, `impact` and `coverage quality`**. The builder already works from a catalog, so most of the work is catalog entries, plus one real change: commands with a sub-command (`coverage quality`, `bundle run`, `init github-actions`).

## Goals / non-goals

- **Goal:** for every command a person types into a terminal or a pipeline, the builder gives the same help it gives `run`: fields in plain words, a check before anything runs, the exact command for each shell, what it does, what it prints and what its exit codes mean.
- **Goal:** the catalog stays true: a flag added to the CLI cannot be forgotten (the parity test already fails for it), and an example in the catalog is a command the CLI accepts (new test).
- **Goal:** the page stays usable with sixteen commands, in a window of 900 × 600.
- **Non-goal:** running the command from the app ("Test it here"), shipping `clrsig` with the app, Docker and GitHub Action targets, multi-step pipeline snippets. They stay in B-015 and are decided separately.
- **Non-goal:** a form for `mcp` and `telemetry` (see the design).
- **Non-goal:** any change to what a command does, or to a file format.

## Requirement review

- **Consistent with the accepted builder proposal** ([CLI Command Builder](2026-11-17-cli-command-builder.md), decision 5: "`run`, `conform`, `diff`; the rest in phase 3"). This proposal is the commands part of that phase 3.
- **Consistent with `CLAUDE.md`:** the builder logic stays in Go (`packages/core/clispec`, `clibuild`), the frontend only shows what the catalog says, and nothing is built in the CLI or the frontend that belongs in the core. No new dependency, no file format change (the catalog is code, not a project file), no feature flag.
- **Size:** batch 1 is small to medium: three catalog entries, sub-command support in `Build` and in the parity test, the page's grouping, and tests. Batches 2 and 3 are mostly catalog entries and two new kinds of file pickers. The work grows with the help text: each input has a plain-language explanation that must be right.
- **Evidence it is needed:** weak. There are no users yet (2026-11-26), so no one has asked. It is the owner's priority, and the three commands of batch 1 are what the project's own CI guide tells people to put in a pipeline.
- **A smaller alternative:** do nothing in the app and point to `docs/guides/cli/`. It costs nothing, but gives none of the checking the builder exists for.
- **Unchanged by this proposal:** the tips window mentions `diff` and `impact` as terminal commands; the builder would then offer them.

### What the CLI has (read 2026-12-01)

| Command | Inputs (arguments, flags) | In the catalog |
|---|---|---|
| `run`, `conform`, `diff` | | yes |
| `validate` | 1 argument, 6 flags | batch 1 |
| `impact` | 3 arguments, 3 flags | batch 1 |
| `coverage quality` | 1 argument, 4 flags | batch 1 |
| `coverage list`, `coverage reset` | 3 flags; 1 argument, 1 flag | batch 2 |
| `bundle run`, `validate`, `import`, `export` | 1 argument, 11 flags; 1 argument, 1 flag; 1 argument, 4 flags; 3 flags | batch 2 |
| `generate`, `request` | 1 argument, 5 flags; 1 argument, 3 flags | batch 2 |
| `init`, `init github-actions`, `config show`, `import` | 1 optional argument, 3 flags; 2 flags; none; 2 arguments, 3 flags | batch 3 |
| `mcp`, `telemetry` (`enable`, `disable`, `status`) | | explained only |

Where the exit codes and examples come from: the command guides in `docs/guides/cli/` mark each example with `<!-- run: exit=… -->`, and a test runs them. The catalog takes its exit codes and examples from there, so they are already checked against the real program.

## Design

### Catalog: sub-commands

A catalog entry for a sub-command is named with its full path, for example `coverage quality`.

- `clibuild.Build` writes the command words (`clrsig`, then each word of the name) before the arguments. Today it writes the program and one word.
- The parity test finds the real command by walking the command tree (`Find` on the words of the name) instead of a list of three.
- Everything else in `Build` is already generic: it goes over the inputs, uses the role (scenario, environment, spec, workspace) to inspect a file, checks "requires" rules, and renders. The command-specific parts are small: the report format checks (`checkReport`) and the note about a project file (`noteProjectFile`, which already names `validate`).

### New kinds of input (batch 2)

- **Bundle file** and **request file** roles, with a file picker. The desktop service lists scenarios, folders, environments and specs today. For `request` it would also list the workspace's request files. A bundle has no fixed place, so it only gets the picker.
- **Destructive commands** (`coverage reset` deletes the recorded coverage of a spec, `generate --force` and `bundle import --on-conflict overwrite` replace files) build text only, as always. `init` is not one of them: it never overwrites anything. The page adds one plain warning line saying what the command deletes or overwrites.
- **Several files in one argument** (`validate a b`, `impact … a b`, `run a b`): the builder offers one, as it does for `run` today. Several is a separate step if wanted.
- **First argument is a choice** (`import postman|insomnia`): needs a choice as an argument. Check in batch 3 whether the form can already show one.

### The page

With sixteen commands the list "What do you want to do?" must not run down the whole form.

```
 COMMANDS (sidebar, as today, one line each, grouped)
   Run and check        clrsig run · conform · validate
   Changes              clrsig diff · impact
   Coverage             clrsig coverage quality · list · reset
   Files and setup      clrsig bundle … · generate · request · import · init · config show

 Page: What do you want to do?
   ◉ Check scenarios before running them      (validate)        ← the chosen command, open
   ▸ Run and check (3) ▸ Changes (2) ▸ Coverage (3) ▸ Files and setup (8)
```

- The chosen command's group is open, the others are one line. The sidebar shows all groups. Both come from the catalog (a `Group` on each command), not from the frontend.
- `mcp` and `telemetry` get one line each under "Also exists", with its help text and a Copy button, but no form: `mcp` needs a setting in an AI client, not a command line to build, and `telemetry` changes the user's settings.
- Each new command keeps everything `run` has: required marks, "requires" rules, report formats where the command has them, a "What this does" part, the exit codes with what a pipeline does with each.

### Architecture and security

- Same layers as now: `clispec` (catalog) and `clibuild` (checks) in the core, `CliBuilderService` in the desktop app, a generic page in the frontend. The builder runs nothing and writes nothing; secrets are not stored (as in the accepted proposal).

## Phasing and acceptance criteria

| Batch | Delivers | Done when |
|---|---|---|
| 1 | `validate`, `impact`, `coverage quality`; sub-command support; page groups | For each, a valid input gives a command the real tree accepts, in every shell; every flag is in the catalog (parity test); each rule ("`--env` needs `--strict`") has a test; the exit codes equal those of the command's guide; the page lists them and fits 900 × 600; `coverage quality` takes the open workspace as its default |
| 2 | `coverage list`, `coverage reset`, `bundle` (four), `generate`, `request`; bundle and request pickers; destructive warnings | As above; each destructive command shows its warning; `request` offers the workspace's request files |
| 3 | `init`, `init github-actions`, `config show`, `import`; "Also exists" for `mcp` and `telemetry` | As above; the argument that is a choice works |

Each batch is its own release. Batches 2 and 3 may share one if batch 1 shows no problems.

## Testing

- **Go:** the parity test over every catalog entry, walking sub-commands. **A new test:** for every catalog command, fill the required inputs with their `Example`, build the command, and parse each rendering with the real command tree (flags, arguments, required flags), as the tips test does. Build tests for each command: a valid input, a missing required input, each "requires" rule, quoting of a path with a space in each shell. The exit codes are compared with the guide's markers.
- **Vitest:** the grouping of the sidebar and the page, the chosen command's group open, "Also exists" without a form.
- **Playwright:** the test double's catalog gets one sub-command (`coverage quality`); a test builds its command; the layout at 900 × 600; the screenshots of the builder (`13`, `14`, `19`) are regenerated and looked at.

## Documentation impact

User guide (the CLI Command Builder section lists the commands), `README-DEVELOPER.md` (how to add a command to the catalog), engineering changelog, backlog B-015, release notes at each release. Later: the tips (tip 9 and the commands of tips 8), the course (chapter 3), the website's screenshots. No What We Check row: no check changes. No format specification change.

## Risks

- **Help text that is wrong** teaches something false. It comes from the command's own help and its guide; the example test checks the commands, not the wording.
- **A long form for `bundle run`** (eleven flags): the builder offers the essential ones and keeps the rest under "More options", as it does for `run`; flags it does not offer are marked deferred and stay in the catalog.
- **The page grows too tall** in a small window; the grouping and the 900 × 600 test are the guard.
- **Destructive commands:** the builder only writes text, but a copied `coverage reset` still deletes. The warning line is not a lock.
- **Catalog and CLI drift:** guarded by the parity test for flags and by the example test for arguments; not for the wording of a flag's help.

## Open decisions

| # | Question | Recommendation |
|---|---|---|
| 1 | Batches and their order | **As in the table:** the three CI gates first |
| 2 | A sub-command is one catalog entry named `coverage quality` | **Yes** |
| 3 | Group the sidebar and the page by purpose (the catalog field is called `Section`) | **Yes,** with the chosen command's group open |
| 4 | `mcp` and `telemetry`: no form, a note | **Yes** |
| 5 | Include destructive commands, with a warning line | **Yes** |
| 6 | Several files in one argument | **Not now:** one, as for `run` |
| 7 | One release per batch | **Batch 1 alone,** then 2 and 3 together if nothing goes wrong |

## Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-12-01 | After release 0.22.0, work on CLI Command Builder enhancements (the other commands); OAuth is postponed | Owner |
| 2026-12-01 | Agreed to all seven recommendations of the open decisions (batches in the order of the table, a sub-command is one entry, grouping, `mcp` and `telemetry` as notes, destructive commands with a warning, one file per argument, one release per batch) | Owner |
