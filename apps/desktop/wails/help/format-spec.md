# Clear Signal — YAML Format Specification

This document describes every file format used by Clear Signal. All files are valid YAML or JSON and share the same schema.

---

## Variable Syntax

Use `{{variableName}}` anywhere in a URL, header value, query param value, or body content. Variable names are case-sensitive.

```yaml
url: "{{baseUrl}}/users/{{userId}}"
headers:
  - name: Authorization
    value: "Bearer {{token}}"
```

Variables are resolved in this order: values extracted by prior scenario steps, then the scenario's own `variables`, then the active environment. Unresolved references are left as-is.

### Dynamic values

`{{$name arg arg key=value}}` generates a value each time it is evaluated. Arguments are separated by spaces; use quotes for text with spaces (`format="MMM d, yyyy"`).

| Function | Result |
|---|---|
| `$guid`, `$uuid` | random UUID v4 |
| `$randomString [length]` | letters and digits (default 8) |
| `$randomAlpha [length]` / `$randomHex [length]` | letters only / hex digits |
| `$randomChoice a b c` | one of the given values |
| `$randomInt [min] [max]` | whole number (default 0–1000) |
| `$randomFloat [min] [max] [decimals=2]` | decimal number (default 0–1) |
| `$randomBool` | `true` or `false` |
| `$timestamp` / `$timestampMs` | Unix time in seconds / milliseconds |
| `$isoTimestamp` | current time, ISO 8601 (UTC) |
| `$date`, `$datetime`, `$time` | current date / date and time / time of day |
| `$calc <expression>` | arithmetic, see below |
| `$randomEmail`, `$randomFirstName`, `$randomLastName`, `$randomFullName`, `$randomPhone`, `$randomWord` | small built-in fake-data set (emails use `example.com`, phones a fictional `555-01xx` line) |

`$date`, `$datetime`, `$time` and `$isoTimestamp` accept an offset (`+7d`, `-2h`; units `s m h d w M y`), `format=` (`yyyy-MM-dd`, `HH:mm`, or `iso`, `rfc1123`, `unix`, `unixms`) and `tz=` (an IANA name such as `Europe/Berlin`; default UTC). Example: `{{$date +7d format="yyyy-MM-dd"}}`.

`$calc` evaluates numbers, variable names, `+ - * / %`, parentheses and `round(x, n)`, `floor`, `ceil`, `abs`, `min`, `max`; for example `{{$calc price * quantity}}` or `{{$calc round(total / 3, 2)}}`. Variable names are written bare (not in braces); their values must be numbers. Integers stay integers (`10 / 5` is `2`), decimals are trimmed (`0.1 * 3` is `0.3`). Division by zero or a non-numeric variable is an error. Nothing else can be called.

Dynamic values also work in environment variable values and in assertion `expected`, `path` and `name`. An unknown function or bad argument is an error (`clrsig validate` finds it; `clrsig run` refuses to send anything).

**When a value is generated**

- A scenario `variables` entry is generated **once per scenario run**; `{{email}}` is identical in every step and assertion of that run.
- An inline call (`{{$guid}}` in a URL) is generated **every time it appears**, so two inline calls differ.
- An environment variable that uses a function is generated **once per command** and shared by all scenarios run by that command (the desktop app generates it per scenario run).
- Random values come from a seed. The report prints it (`seed: N`) when random values were used; `clrsig run --seed N` (or `CLRSIG_SEED=N`) replays the same values. The values of a scenario come from the seed and its title (the file name when it has no title), not from how the file is written on the command line, so a relative path, an absolute path and a copy under another name give the same values; two scenarios with the same title in one run are told apart by their order. Date and time functions read the clock and are not affected by the seed.

---

## Request File

A single HTTP request saved as a `.yaml` or `.json` file.

```yaml
schemaVersion: "1"           # required — always "1" (quoted string)
title: Get User              # required — display name

method: GET                  # required — GET | POST | PUT | PATCH | DELETE | HEAD | OPTIONS | TRACE
url: "{{baseUrl}}/users/{{userId}}"  # required

headers:                     # optional
  - name: Authorization
    value: "Bearer {{token}}"
  - name: Accept
    value: application/json

queryParams:                 # optional
  - name: page
    value: "1"
  - name: limit
    value: "20"

body:                        # optional
  type: json                 # none | json | raw | form-urlencoded | multipart
  content: '{"name":"Alice","email":"alice@example.com"}'

auth:                        # optional — alternative to manual auth headers
  type: bearer               # none | bearer | basic | apikey
  token: "{{token}}"         # bearer only

  # basic auth:
  # type: basic
  # username: "{{username}}"
  # password: "{{password}}"

  # api key auth:
  # type: apikey
  # key: X-API-Key            # header name or query param name
  # value: "{{apiKey}}"
  # location: header          # header | query

timeout: 5s                  # optional — per-request timeout as a duration string (500ms, 5s, 1m30s); omit to use the global default
followRedirects: false       # optional — false returns a 3xx response as it is instead of following it (default true)
```

### Notes

- `auth` and manual `Authorization` headers are mutually exclusive — use one or the other.
- `body.type: none` omits the body entirely; omitting the `body` block has the same effect.
- `Content-Type` is set automatically from `body.type` when not explicitly provided.
- `timeout` is a duration string such as `500ms`, `5s` or `1m`. Request files do **not** accept `timeoutMs` (see **Unknown keys**).
- `followRedirects: false` makes the client return the `301`/`302`/`307`/`308` response itself (with its `Location` header) instead of following it, so a redirect that the OpenAPI spec declares can be asserted and validated. Leave it out for the normal behaviour. It is also accepted on a scenario step's `request` and on a bundle request.
- `body.type: multipart` sets its own `multipart/form-data` Content-Type with a generated boundary. `content` is a JSON array of fields: `n` is the field name, `t` is `text` or `file`, and `v` is the text value or, for files, an absolute path.

  ```yaml
  body:
    type: multipart
    content: '[{"n":"title","t":"text","v":"Report"},{"n":"file","t":"file","v":"C:/data/report.pdf"}]'
  ```

  A plain `name=value&other=value` string is also accepted for text-only forms.

---

## Scenario File

A multi-step workflow for Contract Validation and Spec Conformance.

```yaml
schemaVersion: "1"           # required — always "1" (quoted string)
title: User Lifecycle        # required — display name
description: "Verifies CRUD operations for /users. Run after any changes to the users endpoint or auth middleware."
                             # optional — when to run it and what it proves

specFile: "/absolute/path/to/openapi.yaml"  # optional — absolute path, path relative to this scenario file, or http(s) URL of an OpenAPI 3.x spec; enables schema assertions by operationId

variables:                   # optional — scenario variables, generated once per run, in order
  - name: email              # no spaces, braces or $
    value: "user-{{$randomString 10}}@example.com"   # may use functions, environment variables and earlier variables
  - name: apiToken
    value: "{{token}}"
    secret: true             # optional — masked as *** in reports

steps:
  - label: Login             # required — short action phrase ("Login", "Create order", not "Step 1")
    notes: "Obtain a bearer token. failPolicy stop — all subsequent steps depend on this."
                             # optional — why this step exists, dependencies, what it proves

    request:                 # required (unless requestRef is used)
      method: POST
      url: "{{baseUrl}}/auth/login"
      headers:
        - name: Content-Type
          value: application/json
      body:
        type: json
        content: '{"username":"{{username}}","password":"{{password}}"}'
      # auth:                # optional — an inline request takes every field of a request file, including auth
      #   type: bearer       # bearer | basic | apikey (see Request File); use {{variables}} so secrets stay out of the file
      #   token: "{{token}}"

    # requestRef: "requests/login.yaml"
    # Alternative to inline request — path relative to the scenario file.
    # Use requestRef OR request, never both.

    assertions:              # optional
      - type: status
        operator: eq
        expected: 200
      - type: jsonpath
        path: "$.token"
        operator: ne
        expected: ""

    extractions:             # optional — capture values for use in later steps
      - name: token
        source: jsonpath
        path: "$.token"

    failPolicy: stop         # optional — stop (default) | continue | skip
    disabled: false          # optional — true skips this step without counting as failure
    validateSpec: true       # optional — with specFile set, validate this step's response against the spec (default true); false opts the step out

    timeoutMs: 0             # optional — per-step timeout in ms; overrides the request's own timeout
    retry:                   # optional — re-send the step after a network error or a 5xx response
      maxAttempts: 3         # total attempts, 1–10 (1 = no retry)
      delayMs: 500           # wait between attempts, at most 60000

  - label: Create user
    notes: "POST to /users. Extracts the new user's ID for use in later steps."
    request:
      method: POST
      url: "{{baseUrl}}/users"
      headers:
        - name: Authorization
          value: "Bearer {{token}}"
      body:
        type: json
        content: '{"name":"Diana Prince","email":"diana@example.com"}'
    assertions:
      - type: status
        operator: eq
        expected: 201
      - type: jsonpath
        path: "$.id"
        operator: gt
        expected: 0
    extractions:
      - name: userId
        source: jsonpath
        path: "$.id"
    failPolicy: stop

  - label: Fetch user
    notes: "Verify the user is readable immediately after creation."
    request:
      method: GET
      url: "{{baseUrl}}/users/{{userId}}"
      headers:
        - name: Authorization
          value: "Bearer {{token}}"
    assertions:
      - type: status
        operator: eq
        expected: 200
      - type: jsonpath
        path: "$.name"
        operator: eq
        expected: "Diana Prince"
    failPolicy: continue

  - label: Delete user
    notes: "Clean up — 204 No Content confirms the resource was removed."
    request:
      method: DELETE
      url: "{{baseUrl}}/users/{{userId}}"
      headers:
        - name: Authorization
          value: "Bearer {{token}}"
    assertions:
      - type: status
        operator: eq
        expected: 204
```

### failPolicy values

| Value | Behaviour |
|---|---|
| `stop` | (default) Skip all remaining steps when this step fails |
| `continue` | Run the next step regardless of this step's outcome |
| `skip` | Skip this step if the previous step failed. Only that step counts: not an earlier one, and not one that `skip` itself skipped. Disabled steps are passed over |

### Step timeout and retry

- `timeoutMs` overrides the request's `timeout` (and the global default) for that step. `0` or omitted means no override.
- `retry` re-sends the step when the attempt fails at the network level (connection refused, timeout) or the server answers `5xx`. `maxAttempts` is the **total** number of attempts (so `3` means one try and up to two retries); `delayMs` is the wait between them.
- A failed assertion, a `4xx` response or a spec violation never triggers a retry: those are real results and retrying would hide them. Assertions, extractions and spec validation run on the last attempt only.
- Reports show the attempt count when a step was re-sent (`(3 attempts)`; `attempts` in JSON). A step counts once in totals and coverage however many attempts it took.

### validateSpec

When the scenario sets `specFile`, every step's response is also validated against the matching operation in that spec, and a violation fails the step. Set `validateSpec: false` on a step that intentionally returns something the spec does not describe, such as a negative test.

---

## Environment File

Named sets of variables. Scenarios are environment-agnostic — the same scenario file runs against dev, staging, or prod by switching environments.

```yaml
schemaVersion: "1"           # required
name: local                  # required — display name

variables:
  - name: baseUrl
    value: "http://localhost:3000"

  - name: username
    value: admin

  - name: password
    value: secret
    secret: true             # optional — redacted in request history and reports

  - name: token
    value: ""                # leave empty; filled by a scenario extraction at runtime
    secret: true

  - name: apiKey
    value: "sk-live-abc123"
    secret: true
```

### Notes

- Variable names are case-sensitive and must be valid identifiers (letters, digits, underscores).
- `secret: true` redacts the value in all logs, history, and exported reports.
- Create one environment file per target (e.g. `local.yaml`, `staging.yaml`, `production.yaml`) with the **same variable names** so scenarios are portable across environments.

---

## Assertions Reference

Every assertion evaluates one aspect of the HTTP response.

### `type: status` — HTTP status code

```yaml
- type: status
  operator: eq              # eq | ne | gt | lt
  expected: 200
```

Every assertion may also carry an optional `name:` label. It is saved with the assertion and included in the JSON report (`--format json`); text and JUnit reports always describe the assertion from its type, path, operator and expected value.

### `type: jsonpath` — JSON response body field

```yaml
- type: jsonpath
  path: "$.user.name"       # JSONPath expression
  operator: eq              # eq | ne | gt | lt | contains | matches
  expected: "Alice"
```

`matches` uses Go regular expression syntax.

### `type: header` — Response header value

```yaml
- type: header
  path: Content-Type        # header name (case-insensitive)
  operator: contains        # eq | ne | gt | lt | contains | matches (gt and lt need numeric values)
  expected: application/json
```

A header the server sent more than once (`Set-Cookie`, a repeated `X-Dup`) is read as one list joined with `, `, so `contains` sees every value.

**Cookies are not kept between steps.** A cookie is sent only by a step that sets a `Cookie` header. For a session, extract it from the login response (`source: header`, `path: Set-Cookie`) into a variable such as `sessionCookie`, and send it with a header `Cookie: "{{sessionCookie}}"`.

### `type: schema` — schema validation

Checks the response body against a schema. **It passes only when the body was compared with a schema and fits it.** `schema` is one of two things:

**The `operationId` of an operation** in the spec named by `specFile` at the scenario level. The body is checked against the schema that operation declares for the status the server gave: that status, else its range (`4XX`), else `default`. If the server sent another type than declared, a declared JSON schema is still used. The assertion **fails and says why** when the operation declares no response for the status, that response has no schema, there is only a type that is not JSON, or the body is empty. It does not check headers.

```yaml
- type: schema
  schema: getUserById       # operationId from the linked OpenAPI spec
```

**A schema written in place**, as text: JSON, or YAML in a block (releases up to 0.13.3 could not read a YAML block with nested keys). It needs no `specFile`, checks the body **whatever the status is**, and is read as an OpenAPI 3.0 schema. To require a status too, add a `status` assertion.

```yaml
- type: schema
  schema: '{"type":"object","required":["id"],"properties":{"id":{"type":"integer"}}}'

- type: schema
  schema: |
    type: object
    required: [id]
    properties:
      id: {type: integer}
```

Releases up to 0.13.3 passed, without reading the body, for a status the assertion did not know (an undeclared one; anything but `200` for a schema written in place), and for a response with no schema to compare with.

A value with no `{`, `:` or line break is taken as an `operationId`; anything else as a schema written in place. Write it as text (quoted, or after `|`), not as nested YAML keys.

### `type: duration` — response time

```yaml
- type: duration
  operator: lt              # eq | ne | gt | lt   (lt is the useful one)
  expected: 500             # milliseconds; {{variables}} are allowed
```

Compares the time the request took, in milliseconds (from sending it to the end of the body), with the limit. With `retry`, it is the attempt that produced the response. Wall-clock limits fail on a busy machine: leave a margin. A file that uses it cannot be read by a `clrsig` older than 0.8.0.

### Operator reference

| Operator | Applies to | Meaning |
|---|---|---|
| `eq` | status, jsonpath, header, duration | Equal |
| `ne` | status, jsonpath, header, duration | Not equal |
| `gt` | status, jsonpath, header, duration | Greater than (numeric) |
| `lt` | status, jsonpath, header, duration | Less than (numeric) |
| `contains` | jsonpath, header | String contains substring |
| `matches` | jsonpath, header | Matches regular expression |

---

## Extractions Reference

Capture a value from a response to use as a variable in later steps. An extraction that finds nothing (a JSONPath that is not in the body, a header that was not sent) **fails the step** and the run, like a failed assertion; a header the server sent more than once is one value joined with `, `, and an integer above 2^53 keeps all its digits.

### `source: jsonpath` — from JSON response body

```yaml
- name: userId
  source: jsonpath
  path: "$.id"
```

### `source: header` — from a response header

```yaml
- name: requestId
  source: header
  path: X-Request-ID
```

### `source: status` — the HTTP status code

```yaml
- name: lastStatus
  source: status
  # no path needed
```

---

## Bundle File

A **bundle** is one document that holds several environments, reusable requests and scenarios. It exists so a whole test suite can be generated, shared or pasted as a single block and imported in one step (**File → Import → Bundle (environments + scenarios)…**). Every item uses exactly the formats described above; a bundle only adds a top-level wrapper and a `file` name per item.

```yaml
schemaVersion: "1"                 # required — always "1"
title: Pet Store test suite        # optional — shown in the import preview
description: Smoke and lifecycle tests for the Pet Store API   # optional
specFile: "https://petstore3.swagger.io/api/v3/openapi.json"   # optional — default OpenAPI spec (path or URL) for every scenario

environments:                      # optional — one or more
  - name: staging                  # required
    file: staging                  # optional — saved as environments/staging.yaml (default: derived from name)
    variables:
      - name: baseUrl
        value: "https://staging.example.com"
      - name: apiKey
        value: CHANGE_ME
        secret: true

requests:                          # optional — reusable requests
  - file: check-health             # required — saved as requests/check-health.yaml; scenarios refer to it by this name
    title: Check health
    method: GET
    url: "{{baseUrl}}/health"
    timeout: 5s

scenarios:                         # optional — one or more
  - title: Smoke test              # required
    file: smoke-test               # optional — saved as scenarios/smoke-test.yaml (default: derived from title)
    description: Quick check that the API is up
    specFile: "https://other.example.com/openapi.json"   # optional — overrides the bundle default for this scenario
    steps:
      - label: Health
        requestRef: check-health   # a request from this bundle
        assertions:
          - type: status
            operator: eq
            expected: 200
```

### Rules

- At least one of `environments`, `requests` or `scenarios` must be present.
- Each item takes the same fields as the matching standalone file, except `schemaVersion` (which belongs to the bundle) and the extra `file` key.
- **Unknown fields are errors.** A bundle is checked strictly, so a typo such as `queryParam:` or a misplaced `timeoutMs` on a request is reported at import instead of being silently ignored.
- `file` is a name without extension; it may contain folders (`auth/login`). It must not contain `..`. Names must be unique within each kind.
- `requestRef` in a bundle scenario names a request from the same bundle by its `file` (`check-health`, `check-health.yaml` and `requests/check-health.yaml` all match). On import it is rewritten to the saved location, for example `../requests/check-health.yaml`. A `requestRef` that is not in the bundle and looks like a path is left unchanged and must already exist in the workspace; any other unknown name is an error.
- `specFile` resolves per scenario: the scenario's own value, otherwise the bundle's. At import time the user can override it for all scenarios, for example to point at a local file. A URL is valid; secrets and tokens must never be put in a spec URL.
- Secret values in environments should be placeholders (`CHANGE_ME`) with `secret: true`; never include real credentials.

### Import behaviour

- The bundle is validated before anything is written. Any error stops the import; warnings (for example a `{{variable}}` that no environment defines) do not. A `retry.maxAttempts` above 10 or a negative `timeoutMs` is an error.
- Files that already exist can be skipped, overwritten, or kept by saving the new file as `name-2.yaml`. When a request is renamed this way, scenarios that refer to it are updated to match.
- Files are written atomically. The result is ordinary request, scenario and environment files; the bundle itself is not stored.
- A bundle may be YAML or JSON. Text pasted from a chat window may include a surrounding ``` code fence, which is ignored.
- The same bundle can be used from the command line: `clrsig bundle run` executes every scenario without importing, `clrsig bundle import` saves the files into a workspace, and `clrsig bundle validate` / `export` check and produce bundles.

### Export behaviour

**File → Export → Bundle (environments + requests + scenarios)…** saves the open workspace as one bundle in the format above:

- Every environment, request and scenario file is included (YAML or JSON, any depth below `requests/` and `scenarios/`). Hidden files and folders are skipped, as are files that cannot be parsed; skipped files are listed after the export.
- `file` is the path under its folder without the extension, for example `auth/login`. Scenario `requestRef`s that point at an exported request are rewritten to that name, so the bundle imports cleanly into another workspace.
- If every scenario uses the same `specFile`, it is written once at the top of the bundle.
- **Secret values are replaced with `CHANGE_ME`** so the file is safe to share or paste into a chat. The workspace itself is never changed.
- **A variable that is `secret: true` and whose value is exactly `CHANGE_ME` has no value.** Nothing fills it in, in `clrsig` or in the app: a request that uses it is not sent, and you are told its name. Give it the real value, or a `${NAME}` reference. A variable that is not marked secret keeps the text `CHANGE_ME` as its value.

---

## Conform Baseline File

Written by `clrsig conform --write-baseline <file>` and read by `--baseline <file>`. It lists the violations a team has accepted for now. YAML or JSON by file extension (`.json` is JSON). Unknown fields are errors.

```yaml
schemaVersion: "2"           # required — "2" is written; "1" (older files) is still read; a newer version is refused
violations:                  # sorted, no duplicates, no timestamps (so the file only changes when violations do)
  - operation: "GET /users/{id}"   # required — method and path template from the spec
    check: CS-RESP-005             # required — the ID of the check (see What We Check); "other" for a violation that has none
    where: email                   # optional — the field path, header name or status the violation is about
    rule: ""                       # optional — narrows a check with several rules (which constraint broke; a probe's description); for "other", the validator's own text
    summary: '"email" is missing from the response'   # optional — for people to read; NOT part of the identity
```

A violation is identified by `operation` + `check` + `where` + `rule`. Rewording a message, or a new version of the validator, never turns a recorded violation into a new one. Secret values are replaced with `***`.

**Version 1** (written by clrsig 0.8.9 and earlier) identified a violation by `operation` + `kind` (`request`, `response`, `error`, `probe`) + `detail` (the validator's message text), and had no `check`, `where`, `rule` or `summary`. It is still read and compared by that wording, with a note that the file is in the old format. It is never written back and never edited in place: record a new baseline with `--write-baseline` to upgrade it. Version 2 files cannot be read by older clrsig.

---

## Project File (`clrsig.yaml`)

The defaults of a project for the flags that repeat. Read by `clrsig conform`, `run` and `validate` from the current folder or the nearest folder above it (the search stops at the first file, at a folder that contains `.git`, and at the home folder). `clrsig.yml` and `clrsig.json` are equivalent; a folder may hold only one. `--config <file>` chooses a file, `--no-config` ignores it. It is meant to be committed: it has **no secrets and no variables**, and `${NAME}` is rejected in it (use an environment file).

```yaml
schemaVersion: "1"                    # required — the quoted string "1"; a newer version is refused

spec: specs/openapi.yaml              # conform: the spec argument
environment: environments/ci.yaml     # conform, run: --env
baseUrl: http://localhost:8080        # conform: --base-url

conform:
  readOnly: true                      # --read-only
  negative: false                     # --negative
  failOn: failure                     # --fail-on: failure | warning
  requestTimeoutMs: 10000             # --request-timeout
  maxResponseTimeMs: 0                # --max-response-time
  maxResponseTimeFor: ["/reports=2000", "tag:search=800", "GET /export=0"]   # --max-response-time-for: /prefix=ms, tag:name=ms or "METHOD /path=ms"
  tags: [users]                       # --tags
  paths: [/users]                     # --paths
  baseline: conform-baseline.yaml     # --baseline
  setup: scenarios/login.yaml         # --setup: a scenario that runs first (a login)

run:
  scenarios: [scenarios]              # run, validate: the files and folders to use when none are given
  failFast: false                     # run: --fail-fast

reports:                              # conform, run: --report (repeatable), format=file
  - junit=reports/conform.xml
```

- Every key is optional; a file with only `schemaVersion` is valid. Unknown keys are errors (`x-` keys are kept and ignored), and a key must be spelled exactly (`baseUrl`, not `baseURL`).
- A path is relative to the **folder of the file**, so a command gives the same result from a subfolder and in CI. A URL or an absolute path is used as written.
- **Precedence:** a flag or argument given on the command line, then a `CLRSIG_*` environment variable where one exists, then the file, then the built-in default. `--read-only=false` overrides `readOnly: true`.
- A command that used the file says so on stderr: `Using clrsig.yaml (spec, baseUrl, conform.readOnly from the file)`.
- `run` does not take `spec` from the file: a scenario's own `specFile` decides whether its responses are checked.

---

## Coverage File

Written by the app and by `clrsig run` and `bundle run` with `--workspace`, one per spec, in `{workspace}/.clrsig-coverage/`. It is results, not a project definition: you do not write it by hand.

| Key | Meaning |
|---|---|
| `schemaVersion` | `"1"`. Files written by earlier releases have none and read the same. A file with another version is not read and not replaced. |
| `specFile` | The spec's path from the workspace root, its full path outside it, or its web address. |
| `exercised`, `totalOps`, `totalRuns`, `passedRuns`, `failedRuns`, `lastRunAt` | Coverage and run counts of all runs. |
| `operationResults` | By `"METHOD /path"`: the latest result across all environments (`lastPassed`, `lastRunAt`, and what was seen: `statusCodes`, `hadAuth`, `lastDurationMs`, `slowestDurationMs`). |
| `environments` | By environment: `lastRunAt` and its own `operationResults`. The key is the environment file's path from the workspace root (full path outside it), `none` for a run without one, or `bundle environment <name>`. |

**Reading:** across all environments an operation is failing if its latest result in **any** environment failed. Results stored without an environment (earlier releases) count until the operation is run again. A renamed or deleted environment keeps its results under the old key until the spec's data is reset.

**Compatibility:** `environments` and `schemaVersion` were added; nothing else changed, so there is nothing to migrate. An earlier release reads a new file and shows the latest result across environments, as it always did. If it then records a run, **it drops `environments`**, and what was known per environment is lost until runs are repeated.

---

## File Naming Conventions

| File type | Convention | Example |
|---|---|---|
| Request | `kebab-case.yaml` | `get-user.yaml`, `create-order.yaml` |
| Scenario | `kebab-case.yaml` | `user-lifecycle.yaml`, `checkout-flow.yaml` |
| Environment | `name.yaml` | `local.yaml`, `staging.yaml`, `production.yaml` |

Place requests under `requests/`, scenarios under `scenarios/`, environments under `environments/` within your workspace. A bundle is an import format only and is not stored in the workspace.

---

## Unknown keys

A request, scenario or environment file may hold only the keys this document describes, spelled exactly (also in JSON). **Any other key is an error**, wherever it is, and the message names the spelling probably meant: `unknown key "asertions" in steps[0] (did you mean "assertions"?)`. Releases up to 0.14.1 ignored such a key, so a misspelled `assertions` left a step that checked nothing.

- **Your own keys start with `x-`**, at any level: `x-owner: payments`. They are ignored, and **a save keeps them** with the item they are on, also after you rename or reorder items (releases up to 0.14.1 dropped them). A removed item takes its keys with it, as do a body set to `none`, a changed auth type and a removed retry. A save that rebuilds the file does not keep comments, the order of keys or anchors, and writes a date in an `x-` value as text. The raw YAML editors save the text as typed.
- **Bundles do not carry `x-` keys:** an export leaves them out, because a bundle is made to be shared, and importing a bundle that has one is refused.
- A step’s `title` and `description`, and a request’s `description`, which releases up to 0.3 had, are still ignored.
- Anything may appear inside `expected`.
- Bundles and `clrsig.yaml` have their own rules, in their sections.

## Schema Version

Request, scenario, environment and bundle files carry `schemaVersion: "1"` (a quoted string; some other files have their own version, as their sections say). Always write it. A **different value is refused** (`schemaVersion "9" is not supported`), because reading such a file as version 1 would ignore whatever is new in it. A request, scenario or environment file with **no** `schemaVersion` is still read, as it always has been. Releases up to 0.13.5 accepted any value in these three.
