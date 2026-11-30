# Contract Validation Server

**Status:** In progress. Asked for by the owner on 2026-11-30, who checks it before the 0.19.0 release.

## Summary

The Demo Server and the Conformance Server both come with an OpenAPI spec, so nothing in the app shows **Contract Validation** without one. A third dev server does: a small shop API with **no spec anywhere**, in the release you built against and in a later one.

## Goals / non-goals

- **Goals:** show both sides (an API you use, an API you serve); one switch (the environment) from the old release to the new one; breaks a consumer would feel; one harmless change that passes; one real change that gets through because nothing asserts it.
- **Not goals:** a spec, Swagger UI, coverage, or a general mock server. No new Settings entry: the port is chosen automatically, from 8140.

## Requirement review

- It follows the two existing dev servers (`Help → Dev Servers`), so it is not the “mock servers” feature that `CLAUDE.md` keeps out of scope.
- It listens on `localhost` only, behind the same loopback check. No file format changes, no new dependency, no change to the core.
- Smaller alternative: add routes to the Demo Server. Rejected: its workspace names a spec, which hides the point.

## Design

`Help → Dev Servers → Start Contract Validation Server` starts the server and opens a temporary workspace; stopping removes it and reopens the previous one. Only one dev server workspace can be open at a time.

The same routes are served under `/before` and `/after`. The environments `before` and `after` differ only in that base URL; `before` is selected on opening.

| Change in `after` | Caught by |
|---|---|
| Customer field `email` renamed to `emailAddress` | JSONPath assertion |
| Order `total` sent as text | inline schema assertion |
| Order status `shipped` becomes `SHIPPED` | JSONPath assertion |
| Creating an order answers `200`, not `201` | status assertion |
| Sign-in field `access_token` renamed to `token` | extraction; the step that needs it is not sent |
| Error body `error` becomes `message` | JSONPath assertion |
| Products gain a `rating` field | nothing, rightly: harmless |
| Price `currency` changes from EUR to USD | **nothing: no assertion covers it** |

## Phasing and acceptance criteria

One phase. In the temporary workspace every scenario passes with `before`. With `after`, the consumer and provider scenarios fail for the reasons above and the products scenario still passes, until the user adds a currency assertion. Reports say `Spec: none used`.

## Testing

A Go test runs every scenario of the real temporary workspace against the real server, both ways, and checks that no file there names a spec. Frontend tests cover the menu, status bar and start/stop.

## Documentation impact

User guide (Dev Servers), engineering changelog, release notes.

## Risks

A third menu entry to maintain. The scenarios could be read as proof that all breaks are caught; the currency case says otherwise on purpose.

## Open decisions

None. A Settings entry for the port can follow if wanted.

## Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-11-30 | Build a no-spec demo server for Contract Validation; check it before the release | Owner |
