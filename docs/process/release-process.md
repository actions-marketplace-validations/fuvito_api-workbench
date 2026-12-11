# Release Process

Clear Signal ships from five places simultaneously. This doc covers what to do before, during, and after a release so nothing slips through.

**Distribution channels:**
| Channel | What ships | Automated? |
|---|---|---|
| GitHub Releases | Desktop app (Win/macOS/Linux) + CLI binaries + `.sha256` sidecars | ✓ CI |
| GHCR Docker | `ghcr.io/fuvito/api-workbench` CLI image | ✓ CI |
| Homebrew tap | `brew install fuvito/api-workbench/clrsig` | ✓ CI (post-publish) |
| Scoop bucket | `scoop install clrsig` | ✓ CI (post-publish) |
| GitHub Actions Marketplace | `uses: fuvito/api-workbench@<release tag>` | ✓ auto after initial listing |

---

## 1. Decide the version

| Change type | Version bump |
|---|---|
| Bug fixes only | Patch — `0.1.x` |
| New features, new CLI flags, new commands | Minor — `0.x.0` |
| Breaking CLI/API/file-format changes | Major — `x.0.0` |

### Pre-releases

A tag with a hyphen (`v0.24.0-rc.1`, `v0.24.0-beta.1`) is a pre-release: a build for trying a release before it is the release. The workflow treats it differently on purpose:

- GitHub marks it a pre-release, so `releases/latest` still points at the newest stable one.
- The Docker image gets only its own tag, **not `latest`**.
- `update-tap` is skipped: **Homebrew and Scoop stay on the newest stable release**. The smoke job skips its Homebrew check and runs the others.
- The version inside the `.deb` is `0.24.0~rc.1`, so that it sorts before `0.24.0`; the **file name** keeps the hyphen (`clear-signal_0.24.0-rc.1_amd64.deb`), because GitHub renames a release file that has a `~` in its name.
- `help/changelog.md` gets a `## 0.24.0-rc.1 — date` entry and the user guide's header the same version, so the app reports it. The documents' `uses:` references keep naming the **newest stable** release (`TestDocumentedActionRefsNameThisVersion`), and the README and the user guide do not send readers to files that only the pre-release has.
- When the final release follows, add a `## 0.24.0` entry above the pre-release's, bump the references, and add whatever the documents should now say.

---

## 2. Before — prep work (local)

### 2a. Bump the version in three files

```
apps/desktop/wails/help/changelog.md                   ← new "## X.Y.Z — date" entry at the top
apps/desktop/wails/help/user-guide.md                  ← same
apps/desktop/wails/wails.json                          ← info.productVersion, numbers only (1.2.3-rc.1 → 1.2.3)
```

Then update every `uses:` reference to this Action in the current documents to the new version (`TestDocumentedActionRefsNameThisVersion` fails until they agree). Until the tag is pushed those references name a tag that does not exist, so tag soon after the release commit passes CI.

`help/changelog.md` is the one copy of the release notes (the About dialog shows it) — add a new entry above the others; don't edit old ones.

- [ ] **The documents name the tag you are about to push:** `python scripts/check_release_notes.py v0.x.0` passes (the first entry of `help/changelog.md`, the user guide's version and `wails.json`; the release workflow runs the same and builds nothing if it fails)
- [ ] Version bumped in all three files (also the two version tests: `AboutDialog.test.tsx`, `App.test.tsx`)
- [ ] Release notes entry added in `help/changelog.md`

### 2b. Run the pre-release checks

`python scripts/test_changed.py --all` runs the Go, frontend, browser, document, script and package tests in one go (without the screenshot tests and the sandbox check). The list below is what it stands for; the release is always checked in full, never with the changed-files selection.

All commands from the repo root:

```bash
# Formatting (CI fails on any difference)
test -z "$(gofmt -l $(git ls-files '*.go'))"

# Go tests, all four modules
go test ./packages/core/...
(cd apps/cli && go test ./...)
(cd apps/desktop/wails && go test ./...)
(cd examples/server && go test ./...)

# CLI builds clean
go build -o /tmp/clrsig-check ./apps/cli/...

# The checks CI runs on the scripts: hand-written TypeScript types against the Go structs
python3 -m unittest discover -s scripts
python3 scripts/check_bindings.py

# Frontend type check
cd apps/desktop/frontend && npx tsc --noEmit -p tsconfig.app.json

# Frontend unit tests
pnpm test

# Browser tests against the mock bridge (everything except the live-server smoke tests)
cd apps/desktop/e2e && npx playwright test --grep-invert "smoke|@screenshot"

# Screenshot tests (also regenerates docs/images/ -- look at the diff before committing)
cd apps/desktop/e2e && npx playwright test --grep "@screenshot"
```

- [ ] All commands exit 0
- [ ] A snapshot changed (`apps/cli/testdata/surface.json`, `apps/cli/testdata/reports/`, or the frozen-fields table in `docs/guides/cli/reference.md`)? An addition is a minor release; a removal, rename or retype is a major one, or a minor one after a deprecation. Read the diff.
- [ ] A new check, or a stricter existing one, ships at **warning level** in its first minor release, and the release notes lead with how to adopt it (`--baseline`, `--fail-on warning`).

### 2c. Visual checks

- [ ] Screenshots in `docs/images/` look correct in the README (re-run E2E above if stale)
- [ ] Demo GIF (`docs/demo.gif`) plays without errors — if it looks broken, run the demo tape manually: `vhs docs/demo.tape`
- [ ] engineering changelog (`docs/process/engineering-changelog.md`) has an entry for any significant changes in this release

### 2d. Commit everything

```bash
git add -A
git commit -m "chore: prepare v0.x.0 release"
git push origin main
```

**CI starts by itself again since 2026-12-09** (backlog B-210) on a push to `main` and on pull requests; start it by hand only to repeat a run. Before tagging:

1. Run the full local check: `python3 scripts/test_changed.py --all` (the Go, frontend, browser, document, script and package tests; not the screenshots and not the sandbox).
2. Push, then wait for the CI and the *Vulnerability scan* runs that the push started on that commit (`gh run list --branch main`); if one is missing, start it by hand (`gh workflow run CI --ref main`, `gh workflow run "Vulnerability scan" --ref main`). The macOS leg of the Action self-test only runs when the Action's files changed.
3. Tag **the commit they passed on** (`git tag v0.x.0 <sha>`), not whatever is at the top: a bot can commit to `main` after a push (after a release, the tap bump; the demo GIF job only runs when started, and `[skip ci]` commits start no CI). If a push is rejected because a bot got there first, `git pull --rebase` and push again.

The release workflow itself still starts from the tag, and still needs a macOS runner for the macOS app: if that job is cancelled while it waits, re-run the failed jobs (`gh run rerun <id> --failed`), and check the clock before cancelling anything.

- [ ] The full local check passed (`python scripts/test_changed.py --all`)
- [ ] CI ran on the commit you tag, and is green
- [ ] The *Vulnerability scan* ran on the same commit, and is green

---

## 3. During — tag and push

```bash
git tag v0.2.0        # replace with actual version
git push origin v0.2.0
```

This triggers `release.yml`. Its first job, `check-notes`, compares the tag with the release notes, the user guide and `wails.json`; the others wait for it:

1. `release-windows` — calls `windows-sign.yml`: builds the desktop app and the CLI for Windows, signs them with Azure Artifact Signing (timestamped), builds and signs the installer; a failed signing fails the release
2. `release-macos` — builds desktop app for macOS (arm64 + amd64)
3. `release-linux` — builds desktop app for Linux
4. `cli-binaries` — cross-compiles the Linux CLI (the macOS and Windows CLIs come from the signing workflows)
5. `package-linux` — builds `clear-signal_<version>_amd64.deb` and `clear-signal-linux-amd64.tar.gz` from the Linux desktop app and the Linux CLI with `scripts/package-linux.sh` (a tag with `-` gives the `.deb` the version `x.y.z~rc.n`)
6. `docker` — builds and pushes to GHCR
7. `publish` — downloads all artifacts, generates SHA256 sidecars, creates GitHub Release
8. `update-tap` — runs `scripts/update-tap.py`, auto-commits updated `Formula/clrsig.rb` and `bucket/clrsig.json`
9. `smoke` (`.github/workflows/smoke.yml`) — after publishing, checks as a user would: the Docker image reports the version and validates a mounted spec (no registry login); the Action from the tag installs and runs that release on Linux, macOS and Windows; in clean Ubuntu 22.04 and 24.04 containers the published `.deb` (checked against its `.sha256`) installs with its dependencies, `clrsig --version` is the release, the app stays up for 10 seconds under a virtual display and removing the package leaves no file, and the `.tar.gz` installs for one user and uninstalls cleanly; `brew tap` + `brew install fuvito/api-workbench/clrsig` gives that version on macOS. **It cannot stop a release** (it is already out): a red `smoke` job means fix forward. To run it again for the newest release: Actions → *Post-release smoke* → Run workflow, with the tag. Not covered by it: the remote reference `uses: fuvito/api-workbench@<tag>` (`uses:` takes no variable), the Scoop install, and the desktop apps.

Watch the run at `github.com/fuvito/api-workbench/actions` (or `gh run watch <id>`). The release job installs the pinned Wails CLI (`wails@v2.17.1`, matching `go.mod`); raise the pin together with the app, never to `@latest`.

- [ ] All CI jobs green

---

## 4. After — verify each channel

### GitHub Releases

Go to `github.com/fuvito/api-workbench/releases` and confirm:

- [ ] Release exists and is not marked as draft
- [ ] Pre-release flag is correct (should be set for tags containing `-`, e.g. `v0.2.0-beta.1`)
- [ ] All 17 expected files are attached (13 below, plus the Linux packages from `package-linux`: `clear-signal_<version>_amd64.deb`, `clear-signal-linux-amd64.tar.gz` and their two `.sha256` files):
  - `clrsig-windows-amd64-setup.exe` (desktop installer, Windows)
  - `clrsig.exe` (desktop portable, Windows)
  - `clrsig-darwin-arm64.zip` (desktop, macOS Apple Silicon)
  - `clrsig-darwin-amd64.zip` (desktop, macOS Intel)
  - `clrsig` (desktop, Linux)
  - `clrsig-windows-amd64.exe` (CLI, Windows)
  - `clrsig-darwin-arm64` (CLI, macOS Apple Silicon)
  - `clrsig-darwin-amd64` (CLI, macOS Intel)
  - `clrsig-linux-amd64` (CLI, Linux)
  - `clrsig-darwin-arm64.sha256`
  - `clrsig-darwin-amd64.sha256`
  - `clrsig-linux-amd64.sha256`
  - `clrsig-windows-amd64.exe.sha256`

### Docker (GHCR)

```bash
docker run --rm ghcr.io/fuvito/api-workbench:v0.2.0 --version
docker run --rm ghcr.io/fuvito/api-workbench:latest --version
```

- [ ] Both tags pull and print the correct version (the image gets it from the `VERSION` build argument in `release.yml`; `dev` means the argument was lost)

### Homebrew

The `update-tap` job auto-commits updated SHA256s to `Formula/clrsig.rb`. Verify the formula commit landed on `main`, then test:

```bash
brew tap fuvito/api-workbench https://github.com/fuvito/api-workbench
brew upgrade fuvito/api-workbench/clrsig   # first time: brew install fuvito/api-workbench/clrsig
clrsig --version
```

If the formula SHA256s are wrong (race between publish and update-tap), re-run the `update-tap` job manually from the Actions tab.

- [ ] `clrsig --version` shows the new version via Homebrew

### Scoop

```powershell
scoop bucket add clrsig https://github.com/fuvito/api-workbench
scoop update clrsig   # or install if first time
clrsig --version
```

- [ ] `clrsig --version` shows the new version via Scoop

### GitHub Actions Marketplace

After the initial listing (see `docs/process/manual-steps.md`), subsequent releases are picked up automatically. Verify the new version tag is usable:

```yaml
# In any test workflow
- uses: fuvito/api-workbench@v0.28.8
  with:
    command: conform
    spec: openapi.yaml
    base-url: http://localhost:8080
```

> **Note on major-version tags:** Once the project reaches v1.0.0, maintain a floating `v1` tag so users can pin to `@v1` without tracking every patch. Update it after each minor/patch release:
> ```bash
> git tag -f v1
> git push origin v1 --force
> ```
> Until then, the recommended pin is the full version tag, which is what the documents show.

- [ ] Action works with the new version tag

---

## 5. After — announce (optional but high leverage)

- [ ] Post a short release note in any community channels (GitHub Discussions, Discord, etc.)
- [ ] If this is a significant release, it's a good trigger for one of the two content wedge posts in `docs/process/manual-steps.md`
