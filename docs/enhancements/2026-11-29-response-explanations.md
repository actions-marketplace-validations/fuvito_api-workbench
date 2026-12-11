# Explaining failed responses

**Status:** Done for phases 1 and 2, released in 0.17.0 (2026-11-30). Phases 1 and 2 accepted and built (`conform` keeps its own wording); phase 3 is decided after the new-user test. Source: notes IDEA-007 (a strong candidate, not approved for implementation).

## 1. Summary

When a request or step fails, say what was observed and what to check next, from fixed rules in the Go core. No AI. Say only what the evidence shows.

What exists today (read in the code on 2026-11-29):

| Case | Today |
|---|---|
| Name not found, refused, TLS, timeout | `executor.Explain`: app request screen, `clrsig request`, `run` text report (B-164) |
| The same in a scenario step in the app, and in the other `run` formats | Raw error only |
| The same in `conform` | A second, separate text: `NetworkErrorKind` and `networkAdvice` in `conformance` |
| Contract violations | Findings with expected, got, why, fix and a check ID |
| A value nothing defines | Not sent; the message names it and the places to set it. It does not name an earlier step that should have extracted it |
| `Retry-After`, `WWW-Authenticate` | Not read anywhere in `packages/core` |
| A saved single request | Has no link to a spec. Only a scenario has `specFile` |

## 2. Goals / non-goals

**Goals:** the same explanation on every surface; every sentence traceable to something observed; the raw error and response always kept.

**Non-goals:** a dictionary of status codes; ranking likely causes; reading API-specific error bodies (the 422 example); suggesting similar paths for a 404; correlating several runs; comparing with earlier requests; "was this helpful" buttons; anything for an external assistant; changing or re-sending a request.

## 3. Requirement review

- **Architecture:** rules live in the Go core; the app and CLI only show them. No new dependency. No project file format changes. The scenario JSON report gains a field.
- **Out of scope list:** nothing here is AI.
- **Size:** all of the idea is large and open-ended: every rule needs tests and upkeep. This proposal takes three small phases and stops.
- **Different from the idea record:** it suggests spec rules for 401 and 415 early. They need the operation from a spec, so they can only work in scenarios (and `conform`, which already has findings). They are last here. The record's full finding architecture (its 15.5) is not built first; a shared shape is chosen after two or three real rules.
- **Smaller alternative:** phase 1 only. It finishes B-164 and needs no new rules.
- **Evidence:** no outside user has asked for this or tried it. The new-user test (`docs/planning/new-user-test.md`, task 3: explain one failure) can show which failures people cannot read.

## 4. Design

### Phase 1: the network explanations everywhere

- App scenario step results show the same "What happened / What to check" block as the request screen.
- HTML, Markdown, JSON and JUnit `run` reports carry it. GitHub annotations stay short and are unchanged.
- `conform`: one source of text. `executor.Explain` works from the error value, `conformance` from the stored message, so first find whether the result can keep the explanation. If `conform` output would change, list the changes before building.

### Phase 2: three rules that need no spec

| Rule | Evidence | Says | Does not say |
|---|---|---|---|
| Missing value came from an earlier step | The unresolved name, and an earlier step that declares that extraction | Which step should have set it, and whether it failed, was skipped or was not part of this run | Why the response lacked the value |
| Rate limited or unavailable | 429 or 503 with a `Retry-After` that parses (seconds or date) | How long the server asks to wait | That waiting will fix it. Nothing is retried |
| Not authenticated | 401 | The challenge in `WWW-Authenticate` if there is one; whether an `Authorization` header was sent | That the missing header is the cause: the API may use a key or a cookie, or a proxy may add credentials |

- **When:** in scenarios, only for a step that failed. A step that expects 401 and gets it needs no explanation. On the request screen, whenever the evidence is there.
- **Security:** header values from the request are never quoted. `WWW-Authenticate` comes from the server: show only its scheme, `error`, `error_description` and `scope`, limited in length, passed through redaction.

### Phase 3: one spec rule, in scenarios

415 where the step's `Content-Type` is not among the media types the operation declares for its request. Silent when the operation is not found or declares no request body. Wildcard types must match as the spec means them. It says that the server may accept types the spec does not list.

The 401 rule that reads the spec's security requirements is **not** included: alternative schemes, API keys in queries and cookies, and inherited or removed requirements make wrong advice easy.

## 5. Phasing and acceptance criteria

| Phase | Size | Done when |
|---|---|---|
| 1 | S–M | One test lists every surface and finds the same text for each of the four network cases |
| 2 | M | Each rule has tests where it speaks and where it must stay silent; planted secrets appear nowhere |
| 3 | M | As phase 2, with specs in OpenAPI 3.0 and 3.1 |

Each phase can ship alone. Stop after any of them.

## 6. Testing

Real `httptest` servers and real network errors, on Windows and in CI. For every rule, the silent cases are tests too. A matrix test across report formats, like `scenario_outcome_matrix_test.go`.

## 7. Documentation impact

User guide, `docs/guides/cli/run.md`, a row in the failure catalog for each rule, engineering changelog. `format-spec.md` is not affected.

## 8. Risks

| Risk | Answer |
|---|---|
| Advice that is wrong | Facts and checks only, no ranked causes; silent when evidence is missing |
| Noise on tests that expect an error | Scenario rules only for failed steps |
| A secret repeated in an explanation | Fixed text; the only quoted server values are limited and redacted; planted-secret tests |
| A growing rule list | A new rule needs a failure someone actually could not read |

## 9. Open decisions

| # | Question | Recommendation |
|---|---|---|
| 1 | How far to approve now? | Phases 1 and 2. Decide phase 3 after the new-user test |
| 2 | Does each explanation get a check ID in the catalog? (A review suggested it.) | Yes, a family of its own, added in phase 1, so reports and the docs name the same thing |
| 3 | In 0.17.0? | No. Release what is on `main` first |

## 10. Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-11-29 | Proposal written | Claude Code |
| 2026-11-29 | Phase 1 built, except `conform` wording, which waits for a decision | Claude Code |
| 2026-11-29 | `conform` keeps its own wording. Phase 1 committed on the branch; phase 2 asked for | Owner |
| 2026-11-29 | Phase 2 built | Claude Code |
| 2026-11-30 | Merged to `main`, so phases 1 and 2 are part of 0.17.0. This replaces “not in 0.17.0” | Owner |
| 2026-11-29 | Accepted as recommended: phases 1 and 2; each explanation gets a check ID; not in 0.17.0 | Owner |
