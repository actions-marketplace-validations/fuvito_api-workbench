# Manual Steps — Things That Need You

Code is done; these require a browser, an account, or typing something outside the repo.

---

## GitHub

### Tag and cut the first public release

1. Make sure CI is green on `main`.
2. Run in your terminal:
   ```bash
   git tag v0.1.0
   git push origin v0.1.0
   ```
3. GitHub Actions will build all binaries, push the Docker image, create the GitHub Release, and update the Homebrew formula and Scoop manifest automatically.
4. Visit `github.com/fuvito/api-workbench/releases` and confirm the release looks correct.

- [x] First release tagged and published (`v0.1.0`)

---

### List the action on GitHub Actions Marketplace

Requires a tagged release to exist first (see above).

1. Go to `https://github.com/fuvito/api-workbench`.
2. In the right sidebar, click **"Use this GitHub Action with your project"** (GitHub shows this automatically when an `action.yml` is detected at the repo root).
3. Accept the GitHub Marketplace terms.
4. Fill in the category (suggested: **Testing**) and submit.
5. After listing, users can find it by searching "Clear Signal" or "clrsig" in the Marketplace.

- [x] Action listed on GitHub Actions Marketplace — https://github.com/marketplace/actions/clear-signal-api-contract-validation

---

### Make the GitHub repo public (if not already)

1. Go to `https://github.com/fuvito/api-workbench/settings`.
2. Scroll to **Danger Zone** → **Change repository visibility** → **Make public**.

Marketplace listing and Homebrew tap both require the repo to be public.

- [x] Repository is public

---

### Enable GitHub Packages (GHCR) write permissions

The Docker job in `release.yml` pushes to `ghcr.io` using `GITHUB_TOKEN`. This works automatically for public repos, but if you see a permission error on first push:

1. Go to `https://github.com/settings/packages`.
2. Find `api-workbench` → **Package settings** → set visibility to **Public**.

- [x] GHCR package visibility set to Public (verified — docker job succeeded in v0.2.0)

---

## Homebrew

### Verify the tap works after first release

After the `update-tap` CI job runs (automatically after a tag push), confirm:

```bash
brew tap fuvito/api-workbench https://github.com/fuvito/api-workbench
brew install fuvito/api-workbench/clrsig
clrsig --version
```

If the formula SHA256s are wrong (tap job ran before binaries were fully uploaded), re-run the `update-tap` job manually from the Actions tab.

- [ ] `brew install fuvito/api-workbench/clrsig` works from the tap

---

## Scoop

### Verify the Scoop manifest works after first release

```powershell
scoop bucket add clrsig https://github.com/fuvito/api-workbench
scoop install clrsig
clrsig --version
```

- [x] `scoop install clrsig` works

---

## Signing (done)

macOS (from v0.28.7) and Windows (from v0.28.8) downloads are signed by the release. What the owner keeps up, outside the repository: the Apple Developer Program membership (yearly), the Developer ID certificate and API key in `~/apple-signing` and as GitHub secrets, and the Azure Artifact Signing account `clrsigsigning` (about $9.99 a month; deleting it stops Windows signing and the release then fails). Design and set-up: `docs/enhancements/2026-12-07-macos-signing.md` and `docs/enhancements/2026-12-08-windows-signing.md`.

- [x] macOS binaries signed and notarized
- [x] Windows binaries signed
- [x] Signed Windows app checked on a real Windows PC (2026-12-11): fine

---

## Content

### Write the first two blog posts

Highest-leverage untapped channel once the packaging above is done. Suggested sequence:

1. **"Validate your API against its OpenAPI spec in CI in 10 minutes"** — walks through `clrsig conform` from zero, ends with a GitHub Actions snippet. Targets people searching for how to check an API against its OpenAPI spec in CI.
2. **"Newman alternative: local-first API testing with Clear Signal"** — comparison-driven post for teams already using Postman/Newman. Targets "newman alternative" and "postman alternative open source" searches.

Publish on dev.to, Hacker News (Show HN), and cross-post to any relevant subreddits.

- [ ] Post 1 written and published
- [ ] Post 2 written and published
