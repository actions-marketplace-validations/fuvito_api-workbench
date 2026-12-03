# `clrsig validate`

[← Guide index](README.md)

## Purpose

`validate` reads scenario files and reports mistakes **without sending anything**. With `--strict` it also reports scenarios that are valid but weak. With `--spec` it checks the **OpenAPI document itself**, which is worth doing before you trust any result read against it.

A scenario needs no spec. One that names a `specFile:` file which is not there is **not valid**, with or without `--strict`, because `run` refuses it (an address is not fetched).

It does not talk to your API. To check the API, use [`conform`](conform.md) or [`run`](run.md).

## Synopsis

```text
clrsig validate <scenario-file-or-folder> [more...] [flags]
clrsig validate --spec <openapi-file>
```

## Options

| Option | What it does | Default and limits |
|---|---|---|
| `--strict` | Also warns about a step that checks nothing and extracts nothing, an extraction no later step uses, and (with `--env`) a `{{name}}` that nothing defines. **Warnings then fail the check.** | |
| `--env`, `-e` | With `--strict`: the environment the scenarios will run against. | |
| `--spec` | Also checks this OpenAPI file: a missing `operationId`, a `required` property that is not declared, an example or default that does not fit its schema, paths that differ only in a parameter name. Errors fail; warnings are notes and fail only with `--strict`. A refused spec lists every fault found in one pass, with line numbers; text shows 20 of each check, JSON all. | The scenario files are then optional. |
| `--no-recursive` | For folders: only the top level. | |
| `--format`, `-f` | `text` or `json`. | `text` |
| `--output`, `-o` | Writes the result to a file. | |

The [options every command has](conform.md#options) apply too.

## Examples

### 1. Check a scenario

<!-- run: exit=0 contains="OK" -->
```bash
clrsig validate examples/scenarios/user-lifecycle.yaml
```

**What you will see** (exit code 0):

<!-- output -->
```text
examples/scenarios/user-lifecycle.yaml  OK
```

A folder works too, and ends with a count.

<!-- run: exit=0 contains="0 invalid" -->
```bash
clrsig validate examples/scenarios
```

### 2. A file with a mistake

**What it does:** checks [a scenario](files/broken-scenario.yaml) with an assertion type that does not exist.

<!-- run: exit=1 contains="unknown assertion type" -->
```bash
clrsig validate docs/guides/cli/files/broken-scenario.yaml
```

**What you will see** (exit code 1):

<!-- output -->
```text
docs/guides/cli/files/broken-scenario.yaml
  [step 1] Health: unknown assertion type "statuz"
```

### 3. Valid, but weak

**What it does:** [this scenario](files/weak-scenario.yaml) is valid, yet one step checks nothing.

<!-- run: exit=0 contains="OK" -->
```bash
clrsig validate docs/guides/cli/files/weak-scenario.yaml
```

<!-- run: exit=1 contains="has no assertions" contains="nothing defines" -->
```bash
clrsig validate docs/guides/cli/files/weak-scenario.yaml --strict --env examples/environments/local.yaml
```

**What you will see** with `--strict` (exit code 1):

<!-- output -->
```text
  warning: [step 1] checks nothing: has no assertions and extracts nothing: it passes whenever the request is answered, so a wrong status or body would go unnoticed
  warning: [step 2] unused extraction: uses {{nowhere}}, which nothing defines: not a scenario variable, not extracted by an earlier step and not in the environment
  warning: [step 2] unused extraction: extracts "unused", but no later step uses {{unused}}
```

### 4. Check the spec itself

<!-- run: exit=0 contains="OK" -->
```bash
clrsig validate --spec examples/server/openapi.yaml
```

**Spec report (from 0.28.3).** `--format html` or `markdown` with `--spec` and no scenario files writes the report as a page (the CLI Command Builder does not offer these two). The result says whether the spec loads and counts the errors and warnings (above the findings for a refused spec, below them otherwise). A spec that is **refused** lists every fault found in one pass (CS-SPEC-006), and each wrong example or default is named, not only the first. Each finding gives the line where the operation, path or component starts, which is not always the line of the faulty field. "In one pass" is not a promise of every fault: a document that cannot be read, or with a `$ref` that cannot be followed, stops at the first, so run it again after correcting. Text output lists 20 findings of each check and counts the rest; `--format json` holds them all, with `check`, `severity`, `where`, `line`, `why` and `fix`, and `loads` for the spec. Exit codes are unchanged. **Possible problems (from 0.28.3):** a component nothing refers to (CS-SPEC-007), a success response without a schema (CS-SPEC-008) and a secured operation without a `401` or `403` (CS-SPEC-009). They **may or may not be errors**, are listed apart (`possible` in JSON), and change neither the verdict nor an exit code, also with `--strict`.

## Reading the result

| Line | Meaning |
|---|---|
| `OK` | Nothing was found. It does **not** mean the scenario will pass: nothing was sent. |
| `[step N] label: …` | A mistake in that step. |
| `warning: …` | Only with `--strict` (or from `--spec`). |
| `PARSE ERROR: …` | The file could not be read, or is not valid YAML or JSON. |

| Exit code | Meaning |
|---|---|
| 0 | No errors (and, with `--strict`, no warnings). |
| 1 | A file has errors or warnings, or is not valid YAML or JSON. |
| 2 | A file could not be read (for example, it does not exist), or the command was wrong. |

## What to do next

| Result | Next step |
|---|---|
| An error in a step | Fix it; the keys and values allowed are in the [format spec](../../../apps/desktop/wails/help/format-spec.md). |
| `has no assertions` | Add at least a `status` assertion. |
| `which nothing defines` | Add the value to the environment, or extract it in an earlier step; check the spelling. |
| `extracts "x", but no later step uses` | Use it, or remove the extraction. |
| All `OK` | [`clrsig run`](run.md) it. |

## Common mistakes and limits

- **A misspelled or unknown key is a parse error**, with the spelling probably meant. Your own keys start with `x-`. Releases up to 0.14.1 ignored such keys, here and in `run`.
- Releases up to 0.13.5 reported `OK` for a method that does not exist, and exited 1 for a file they could not read.

## Related commands and the desktop app

[`run`](run.md). The desktop app's scenario editor validates a file as you save it.
