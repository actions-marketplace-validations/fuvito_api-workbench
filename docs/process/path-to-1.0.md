# What separates 0.x from 1.0

Status: **Proposed criteria, for the owner to accept or change** (backlog B-037, written 2026-11-24). Nothing here is built because of this document; it names what "1.0" would promise and where each promise stands today.

## What 1.0 would promise

1.0 is a promise to people who put Clear Signal in a pipeline: **what passes today passes tomorrow unless you upgrade on purpose, and an upgrade never silently changes what a file means.** That is a promise about four surfaces:

1. **The files you write** (requests, scenarios, environments, bundles, the project file, baselines): readable by every 1.x release, with migrations for breaking changes.
2. **The command line:** command and flag names, exit codes and the shape of the JSON report.
3. **The checks:** a check ID keeps its meaning; a new check never makes an existing green run red without a documented way to adopt it.
4. **The release:** signed, reproducible binaries and a stable GitHub Action.

## Criteria and where they stand

| # | Criterion | Today (0.10.0) | To do before 1.0 |
|---|---|---|---|
| 1 | **A schema migration policy** is accepted and followed | Done (2026-12-11): the owner accepted the whole policy ([schema-migration-policy.md](schema-migration-policy.md)); followed for the baseline (v1 to v2) | `clrsig migrate` is built the first time a hand-written format needs a breaking change (not before) |
| 2 | **A frozen command-line surface**: documented commands, flags and exit codes change only in a minor release with a deprecation first, and are removed only in a major | Done (2026-12-11): `TestSurface` snapshots every command, flag, type and default; the exit-code table in `reference.md` is checked against a list in the test; "Stable in 1.x" in `reference.md` says what is frozen | Nothing; a deprecation warning in the CLI is built when the first deprecation is needed |
| 3 | **The JSON report is an interface**: fields are added, never renamed or removed in 1.x | Done (2026-12-11): a shape snapshot per JSON report (`apps/cli/testdata/reports/`) fails CI on an added, removed, renamed or retyped key; the top-level fields are tabled in `reference.md` and checked against the snapshots | Nothing; the owner chose to freeze the shapes as they are (2026-12-11) |
| 4 | **Check IDs are stable** and every check is in the catalog | Done: IDs in `packages/core/checks`, guard tests keep the catalog and the code equal; decided 2026-12-11: a retired check is removed from the catalog (see the compatibility rule) | Nothing |
| 5 | **A new check never turns a green run red without a way in** | Done (2026-12-11): a checklist line in `release-process.md` and a sentence in "Stable in 1.x"; `--baseline` and `--fail-on warning` are the adoption path | Nothing |
| 6 | **Signed builds** (Windows code signing, macOS notarization) | Done: macOS from v0.28.7, Windows from v0.28.8 (B-035); the signed app was checked on a Windows PC (2026-12-11) and is fine | Watch SmartScreen: a new certificate has little SmartScreen reputation, so a warning can remain for a while |
| 7 | **The GitHub Action is tested** and pinned by a major tag | Self-tested in CI against the example server; users can pin `@v0.x.y` | Publish a moving `v1` tag **at 1.0** (owner, 2026-12-11: not before); the self-test pins the latest release |
| 8 | **Documentation is complete and checked**: user guide, format spec, catalog, CI guide | Guard tests for the format spec, the catalog, the versions and the Markdown links | Screenshots in the guide (B-013); a docs pass by someone who has not built it |
| 9 | **Cross-platform confidence**: CI runs on the three desktop platforms | CI runs the Go and frontend tests on Linux, and since 2026-12-09 the core and CLI Go tests on Windows too; release builds run on all three, and the post-release smoke runs the Action on Linux, macOS and Windows | The CLI tests on a macOS runner (scarce, so only before a release), and a smoke test of the installed desktop app |
| 10 | **Evidence of use**: people other than the author run it in a pipeline and report findings | The sandbox repository and the failure catalog exist; no outside reports tracked yet | A few real users; issues with check IDs from outside (the new templates ask for them) |
| 11 | **Known gaps are listed, not hidden** | Done (2026-12-11): `what-we-check.md` section 3 reviewed; added CS-GAP-020 (specs of several files), CS-GAP-021 (APIs that are not HTTP request and response) and CS-GAP-022 (unsigned Linux packages); the README names the scope | Review again before 1.0 for anything new |

## The compatibility rule proposed for 1.x

- **Minor release (1.x.0):** may add commands, flags, report fields, check IDs, file fields (additive), and may change the default of nothing. A flag or command is deprecated by printing a warning for at least one minor release before a major removes it.
- **Patch release (1.x.y):** fixes only; a fix that makes a check stricter counts as a new check and ships in a minor release with the adoption path.
- **Retired checks:** a check that is no longer made is removed from the catalog and its ID is never reused. A baseline that still names it lists it under *fixed* (no longer found), so nothing breaks; the release notes name the retired ID. Removing a check never makes a run fail.
- **Major release (2.0):** may remove deprecated flags and bump a file `schemaVersion` with a migration.

## What is deliberately not required for 1.0

Hosted services, accounts, team features, an OS credential store, GraphQL, WebSockets, gRPC, load testing and mock servers are out of scope (`CLAUDE.md` section 9); they are not part of the promise.

## Decision for the owner

Accept this list, or change it. Recommendation: **accept as it stands, aim for 1.0 when criteria 1, 2, 3, 6 and 10 are met** (they are the ones that cost a user real trouble if missed); the others can land before or just after. Until then 0.x releases keep the same discipline, so the move to 1.0 is a decision about promises, not a rewrite.
