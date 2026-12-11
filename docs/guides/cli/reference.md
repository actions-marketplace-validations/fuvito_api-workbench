# Reference: exit codes, reports and shared options

[← Guide index](README.md)

## Exit codes

**0** is the only success. A script should treat every other code as a failure.

| Command | 0 | 1 | 2 |
|---|---|---|---|
| `conform` | No failures (also with only warnings, a probe not checked included, or only known violations) | A violation, or an operation that could not be checked | The spec or the command was wrong, or the filters matched nothing |
| `conform --list` | The spec was read | | The spec or the command was wrong |
| `run` | Every scenario passed | A scenario failed | A file could not be read or parsed, nothing was found, or the command was wrong |
| `validate` | No errors (with `--strict`, no warnings) | A file has errors or warnings, or does not parse | A file could not be read, or the command was wrong |
| `request` | A response arrived, **with any status** | Not sent, or no response | A file could not be read, or the command was wrong |
| `generate` | The files are as the spec says | | The spec was wrong, or a file is in the way |
| `diff` | No change at or above `--fail-on` | At least one | A spec could not be read, or the command was wrong |
| `impact` | No scenario step is affected | At least one is | A spec or a file could not be read |
| `import` | Converted (or listed) | Some files could not be written | The file could not be read, or is not a supported export |
| `coverage list`, `reset` | Done | | The workspace is not a folder, or the command was wrong |
| `coverage quality` | The report was made | With `--fail-on-gaps`: a gap, or nothing recorded | The spec or the command was wrong, or the workspace is not a folder |
| `bundle validate` | Valid | It has errors | It could not be read or parsed |
| `bundle run` | Every scenario passed | A scenario failed | The bundle is invalid or unreadable |
| `bundle import` | Done | | The bundle is invalid or unreadable |
| `config show`, `init` | Done | | It could not be done |

## Stable in 1.x

From 1.0 a script that works keeps working through every 1.x release. What that covers, and what it does not:

- **Frozen:** the commands and flags listed below, their types and defaults, the exit codes in the table above, and the fields of the JSON reports below. A 1.x release may **add** commands, flags and report fields; it does not remove, rename or retype one. A removal is announced by a deprecation first and happens only in a major release.
- **Not frozen:** the text, `markdown` and `html` output, the messages on stderr, the order of items in a list, and the *values* of a field (a message may be reworded).
- **Not promised in 1.0:** `mcp`, `telemetry`, `config show`, and anything marked experimental.
- A new check, or a stricter existing one, starts at warning level in its first minor release; the release notes say how to adopt it (`--baseline`, `--fail-on warning`).

The frozen commands and flags are the snapshot `apps/cli/testdata/surface.json`; the report shapes are `apps/cli/testdata/reports/`. CI fails when either differs from the program. Frozen commands: `conform`, `run`, `validate`, `diff`, `impact`, `coverage`, `generate`, `request`, `bundle`, `import`, `init`.

<!-- stable-fields:start -->
| Report (`--format json`) | Top level | Fields (frozen) |
|---|---|---|
| `bundle run` | object | `bundle`, `clrsigVersion`, `counts`, `durationMs`, `outcome`, `passed`, `reportVersion`, `scenarios` |
| `conform list` | object | `operations`, `specTitle`, `specVersion`, `values` |
| `conform` | object | `baseURL`, `clrsigVersion`, `counts`, `durationMs`, `operations`, `outcome`, `passed`, `reportVersion`, `specTitle`, `specVersion` |
| `coverage list` | array of objects | `covered`, `exercised`, `failedRuns`, `failing`, `lastRunAt`, `noResult`, `notCovered`, `passedRuns`, `passing`, `percent`, `specFile`, `totalRuns`, `total` |
| `coverage quality` | object | `errorsNeverTriggered`, `happyPathOnly`, `hasGaps`, `neverExercised`, `securedNeverAuthed`, `specTitle`, `specVersion`, `totalRuns`, `totals`, `workspace` |
| `diff` | object | `changes`, `failOn`, `failed`, `hasBreaking` |
| `generate` | object | `dryRun`, `generated`, `outputDir`, `skipped`, `specTitle`, `specVersion` |
| `impact` | object | `affectedScenarios`, `breakingChanges`, `scenarios` |
| `import` | object | `collection`, `dryRun`, `files`, `skipped` |
| `request` | object | `body`, `durationMs`, `error`, `headers`, `method`, `sizeBytes`, `statusCode`, `status`, `url` |
| `run` | object | `clrsigVersion`, `counts`, `durationMs`, `outcome`, `passed`, `reportVersion`, `scenario`, `specUsed`, `steps` |
| `validate` | array of objects | `error`, `issues`, `path`, `valid` |
<!-- stable-fields:end -->

A field is listed by name under its report; its nested fields are in the shape file of that report. A field that appears only for some inputs (for example an error) is listed too.

## Reports

| Command | `--format` values | `--report` (extra files) | `--output` |
|---|---|---|---|
| `conform`, `run`, `diff`, `bundle run` | `text`, `json`, `junit`, `html`, `markdown`, `github` | Yes, every one but `github` | Yes |
| `coverage list`, `quality` | `text`, `json`, `csv`, `markdown`, `html` | No | Yes |
| `validate` | `text`, `json` | No | Yes |
| `impact` | `text`, `json` | No | Yes |
| `import`, `generate` | `text`, `json` | No | There `--output` is the **folder** for the files written |
| `request` | `text`, `json` | No | No |

| Format | Use it for |
|---|---|
| `text` | Reading in a terminal. |
| `json` | Your own scripts. |
| `junit` | A CI system's test view. |
| `html` | One file to send to a person. |
| `markdown` | A pull request comment or a job summary. |
| `github` | Annotations on a GitHub pull request. |
| `csv` | A spreadsheet. |

**Reports can hold sensitive data.** They mask what is recognized as a credential, and they can miss some. `request` prints the response **as it is**. See [what we check](../../../apps/desktop/wails/help/what-we-check.md) (CS-RUN-011).

## Options every command has

| Option | What it does |
|---|---|
| `--config` | The project file to use, instead of the `clrsig.yaml` found in this folder or above it. |
| `--no-config` | Ignores any project file. |
| `--client-cert`, `--client-key` | A certificate and key for mutual TLS (PEM; the key without a password). |
| `--ca-cert` | Extra certificate authorities to trust. |

## Project file, environments and secrets

- `clrsig.yaml` gives defaults for options you would repeat. **An option on the command line wins.** [`config show`](config-show.md) says where each value comes from; [`init`](init.md) creates the file.
- An **environment** file fills the `{{name}}` places. `--var name=value` replaces one for a single run, where the command has `--var`.
- Write a secret as `${NAME}` in the environment file: the value is read from the process environment when the command runs. If `NAME` is not set, a warning says so. **Read that warning:** the text `${NAME}` is then used as the value.

The keys of every file are in the [format spec](../../../apps/desktop/wails/help/format-spec.md).
