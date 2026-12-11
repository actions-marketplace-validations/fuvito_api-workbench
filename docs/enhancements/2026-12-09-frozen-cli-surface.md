# A frozen command-line surface and JSON reports (1.0 criteria 2 and 3)

**Status:** Done (2026-12-11). Backlog: B-037 (what separates 0.x from 1.0), `docs/process/path-to-1.0.md` criteria 2, 3 and 5.

## 1. Summary

The 1.0 promise says a script that works today keeps working: command and flag names, exit codes and the JSON report do not change in a 1.x release. Today nothing stops a rename. `TestCatalogMatchesCobra` only checks that the CLI Command Builder's catalog matches the commands; exit codes are documented in `docs/guides/cli/reference.md` but not tested; the JSON reports have no test of their shape at all.

Make the promise a test. A **snapshot of the command tree** and a **snapshot of the shape of each JSON report** are stored in the repository. A change to either fails CI until the snapshot is updated on purpose, so the diff in the pull request shows exactly what a script could notice. Removing or renaming something is then visibly a breaking change, to be made only with a deprecation first (`path-to-1.0.md`, "The compatibility rule proposed for 1.x").

## 2. Goals / non-goals

- **Goals:** (1) a test that fails when a command, a flag, a flag's type, or a documented exit code changes; (2) a test that fails when the shape of a JSON report changes (a key added, removed, renamed, or its type changed); (3) the stable fields written down for users; (4) the rule that a new check starts at warning level, in the release process.
- **Non-goals:** a deprecation mechanism in the CLI (printing a warning for an old flag) is a later proposal, built when the first deprecation is needed; freezing text output, which is for people; freezing HTML reports; JUnit and SARIF, which follow their own standards; the desktop app; a `v1` tag for the GitHub Action (criterion 7).

## 3. Requirement review

- **Consistent with** `CLAUDE.md`: tests and documents only, no new dependency (Go `testing` and `encoding/json`), no change to a serialized project file, no change to behaviour.
- **Size:** medium: about eight command report shapes and one command tree, each a test against the example server or a fixture; no release is needed to ship it.
- **Not unnecessary:** without it 1.0 is a sentence in a document. A smaller alternative, documenting the surface without a test, does not survive the first careless rename.
- **Risk to the owner's speed:** every deliberate change to a report now needs `go test -update` and a reviewed diff. That is the point, and the cost is a minute.

## 4. Design

**Command tree snapshot.** `apps/cli/testdata/surface.json`: for every command path, its flags (name, shorthand, type, default, whether it repeats) and its hidden state, produced by walking the Cobra tree in a test. The test compares the live tree with the file and prints a readable diff; `go test ./apps/cli -run TestSurface -update` rewrites the file. Exit codes: the table in `reference.md` is parsed by a test and compared with a small table in the test that names, for each command, the codes it returns (the code paths already have tests; this ties the document to them so neither drifts).

**Report shape snapshots.** For each command that prints JSON (`conform`, `run`, `validate`, `diff`, `impact`, `coverage`, `generate`, `bundle validate`, `conform --list`), a test runs it against a fixture and reduces the output to its **shape**: every key path with its JSON type (`object`, `array`, `string`, `number`, `boolean`, `null`), arrays by the union of their elements, values dropped. The shape is stored in `apps/cli/testdata/reports/<command>.shape.json`. A shape is compared for equality, with `-update` to record a change. Values are never compared: a fix that changes a message must not fail the test.

**What 1.x allows (from path-to-1.0.md).** Adding a key is a minor release and updates the snapshot; removing, renaming or retyping a key is a major release, or a minor one after a documented deprecation.

**Documentation.** `docs/guides/cli/reference.md` gets a "Stable in 1.x" section: the commands and flags that are frozen (those in the snapshot), the report fields that are frozen (a table made from the shape files by a test that checks the table against them), and the commands that are not frozen (see open decision 2).

**Release process.** Criterion 5: a new check, or a stricter existing one, ships at warning level in its first minor release, with the adoption path (`--baseline`, `--fail-on warning`) in the release notes. Written into `release-process.md` as a checklist line.

## 5. Phasing and acceptance criteria

1. **Command tree and exit codes.** `TestSurface` and the exit-code table test pass; renaming a flag in a scratch change fails them with a readable diff.
2. **Report shapes.** One shape test per JSON report; adding a key to a report in a scratch change fails the matching test.
3. **Documents and the release rule.** "Stable in 1.x" section; release-process line; path-to-1.0 criteria 2, 3 and 5 updated.

Each phase ships on its own and needs no release.

## 6. Testing

The tests are the feature. Check each by hand once: change a flag name, a report key and an exit code in a scratch branch and see the right test fail with a message that says "this breaks scripts: update the snapshot only if you mean it".

## 7. Documentation impact

`reference.md`, `release-process.md`, `path-to-1.0.md`, the engineering changelog. `format-spec.md` is for project files and does not change; the report schemas live in `reference.md`.

## 8. Risks

- **A snapshot nobody reads:** a developer runs `-update` without looking. Mitigation: the diff is in the pull request; CLAUDE.md and the release process say a removal needs a deprecation first.
- **Fixtures that are not typical:** a field that appears only for some inputs (an error case) is not in the shape. Mitigation: each report test runs a passing and a failing fixture and takes the union.
- **Freezing too much:** a report field that is really internal gets frozen. Mitigation: review the first shapes with the owner and hide or drop what should not be promised before 1.0.

## 9. Open decisions

1. **Shape equality or "old is a subset of new"?** Recommendation: equality with `-update`. A subset check lets additions go unrecorded, and then they are unprotected.
2. **Which commands does 1.0 promise?** Recommendation: `conform`, `run`, `validate`, `diff`, `impact`, `coverage`, `generate`, `request`, `bundle`, `import`, `init`. Not promised in 1.0: `mcp`, `telemetry`, `config show` and anything marked experimental. Say so in the reference.
3. **Is stderr text part of the promise?** Recommendation: no. Only exit codes, flags and JSON.

## 10. Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-12-09 | Proposed | Claude, for the owner |
| 2026-12-11 | Accepted by the owner. The three open decisions follow the recommendations: shapes compared for equality with `-update`; the promised commands are those listed in decision 2; stderr text is not promised | Owner |
| 2026-12-11 | Built. Differences from the text: `bundle validate` has no `--format`, so it has no JSON report; `conform --list` has one and is frozen; `run`, `conform`, `diff`, `impact`, `coverage list`, `coverage quality`, `generate`, `import`, `request` and `bundle run` each have a shape file | Claude |
