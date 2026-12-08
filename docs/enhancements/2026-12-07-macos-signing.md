# macOS signing and notarization

**Status:** Agreed; phase 1 written, not yet run on GitHub (2026-12-07). Backlog B-035, macOS half.

## 1. Summary

macOS blocks our downloads because they are not signed. Sign them with a Developer ID certificate and have Apple notarize them in the release workflow, so a download opens without `xattr` or right-click workarounds.

## 2. Goals / non-goals

- **Goals:** signed and notarized desktop apps (arm64, amd64) and macOS `clrsig` binaries.
- **Non-goals:** Windows signing (stays in B-035), Mac App Store, `.dmg` or `.pkg` installers, auto-update, signing releases already published.

## 3. Requirement review

- No new dependency: `codesign`, `notarytool` and `stapler` come with the macOS runner. No file format or Go code change.
- Un-postpones the macOS half of B-035 (owner, 2026-12-07).
- Smaller alternative: sign the desktop apps only. Not recommended; people who download `clrsig` with a browser would still be blocked.

## 4. Design

**Workflow.** A reusable workflow `macos-sign.yml` builds, signs, notarizes and checks. `release.yml` calls it; it can also be started by hand, which publishes nothing.

1. Import the certificate into a temporary keychain; delete the keychain at the end, also on failure.
2. `codesign --options runtime --timestamp` on each app and binary.
3. `xcrun notarytool submit --wait`; on rejection print Apple's log.
4. Desktop apps: `xcrun stapler staple`, then zip. A bare binary cannot be stapled, so macOS asks Apple online on its first launch.
5. Check with `codesign --verify --strict` and, for the apps, `stapler validate` and `spctl --assess`.

The macOS CLI builds move from the Linux job to this one. Checksums are still made afterwards, from the signed files.

**Missing secrets** fail the release. It must not publish unsigned files without saying so.

**Bundle identifier.** Wails gives `com.wails.<name>`. Set `com.clrsig.desktop` in `apps/desktop/wails/build/darwin/Info.plist`.

**Security.** Secrets live only in GitHub repository secrets. The private key is kept outside the repository. Pull requests from forks get no secrets.

## 5. Owner setup

Run in Git Bash, outside the repository. Put your own name, email and country in the second command.

```bash
mkdir -p ~/apple-signing && cd ~/apple-signing
openssl genrsa -out developerid.key 2048
MSYS_NO_PATHCONV=1 openssl req -new -key developerid.key -out developerid.csr -subj "/emailAddress=you@example.com/CN=Your Name/C=US"
```

**Certificate.** At <https://developer.apple.com/account/resources/certificates/add> choose **Developer ID Application** (G2 Sub-CA), upload `developerid.csr`, and save the downloaded `.cer` in `~/apple-signing`. Only the account holder can create this type. Then make the `.p12`; it asks for a new password.

```bash
openssl x509 -inform DER -in developerID_application.cer -out developerid.pem
openssl pkcs12 -export -legacy -inkey developerid.key -in developerid.pem -out developerid.p12
```

`-legacy` is there because macOS may refuse the newer OpenSSL 3 encryption.

**API key for notarization.** App Store Connect → Users and Access → Integrations → App Store Connect API → Team Keys. Request access if asked, then make a key with the **Developer** role. Note the **Key ID** and **Issuer ID**; the `.p8` file downloads only once. Save it in `~/apple-signing`.

**Secrets.**

```bash
base64 -w0 developerid.p12 | gh secret set APPLE_CERTIFICATE_P12 -R fuvito/api-workbench
gh secret set APPLE_CERTIFICATE_PASSWORD -R fuvito/api-workbench   # asks for the value
gh secret set APPLE_API_KEY_P8 -R fuvito/api-workbench < AuthKey_XXXXXXXXXX.p8
gh secret set APPLE_API_KEY_ID -R fuvito/api-workbench
gh secret set APPLE_API_ISSUER_ID -R fuvito/api-workbench
```

Keep a backup of `~/apple-signing` somewhere safe (a password manager). Never commit it.

## Handoff: continue on the Mac (2026-12-07)

**Where we are**

- The Apple Developer account is enabled.
- No Developer ID certificate, API key or GitHub secret has been made yet.
- `macos-sign.yml`, the `release.yml` change and the bundle identifier are written. A local arm64 build has the identifier and passes `codesign --verify` with an ad-hoc signature.
- Until the five secrets exist, a release fails at the macOS job.

**Next, in order**

1. `git pull`, and sign in with `gh auth login`.
2. Make the certificate and secrets as below. On the Mac this replaces the Git Bash and `openssl` commands in section 5.
3. With the workflow on `main`, start it by hand: `gh workflow run macos-sign.yml`.

**Certificate on the Mac**

1. Keychain Access → Certificate Assistant → Request a Certificate From a Certificate Authority → "Saved to disk".
2. Upload the request as in section 5 (Developer ID Application, G2 Sub-CA), then double-click the downloaded `.cer`.
3. In Keychain Access → My Certificates, export "Developer ID Application: …" as `developerid.p12` with a password, into `~/apple-signing`.
4. Make the API key as in section 5.
5. `base64 -i developerid.p12 | gh secret set APPLE_CERTIFICATE_P12 -R fuvito/api-workbench`, then the other four `gh secret set` commands from section 5.

**The Mac also allows** what section 7 says we cannot do: signing can be tried locally, and a first launch of a downloaded build can be checked.

**To build the app locally:** Go 1.26, Node 22, pnpm 9, Xcode command line tools, `go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1`, then `wails build` in `apps/desktop/wails`.

**Also open from the last session:** the landing page changes (commit `e5b3149`, not released) have not been seen in a real desktop app; look at them on the Mac.

## 6. Phasing and acceptance criteria

1. **Build:** workflow and bundle identifier. Done when a hand-started run is green: Apple accepts all four files and the checks pass.
2. **Release:** the next release uses it. Done when a Mac opens the downloaded app and runs the downloaded `clrsig` with no override.
3. **Documents:** remove the unsigned-binary workarounds, only after phase 2.

## 7. Testing

The hand-started run is the test; nothing here can run on Windows. A first launch on a real Mac is a manual check, and we have no Mac.

## 8. Documentation impact

`README.md`, `README-DEVELOPER.md`, `docs/guides/cli/getting-started.md`, `docs/process/manual-steps.md`, the release changelog, the engineering changelog, B-035.

## 9. Risks

- The first notarization of a new account can take much longer than later ones.
- The certificate expires after some years, and the yearly membership must be kept for new releases to be notarized.
- An individual account shows the owner's legal name as the developer.
- A macOS runner is already a weak point of the release (cancelled jobs); this adds waiting time to it.

## 10. Open decisions

None. See the decision log.

## 11. Decision log

- 2026-12-07: owner asked for macOS signing; developer account is enabled.
- 2026-12-07: owner decided to sign the CLI binaries too (identifier `com.clrsig.cli`) and to use `com.clrsig.desktop` for the app.
