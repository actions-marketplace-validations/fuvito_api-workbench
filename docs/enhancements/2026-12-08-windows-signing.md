# Windows code signing

**Status:** In progress: the workflow is written; the Azure account, roles, identity and GitHub settings exist (2026-12-08); waiting for identity validation, then the certificate profile (5.5) and the test (5.8). Backlog B-035, Windows half. Facts about Microsoft's service were read on 2026-12-08; check them again if much time has passed.

## 1. Summary

Windows downloads are unsigned: they show "Unknown publisher" and a SmartScreen warning. Sign them in the release workflow with **Azure Artifact Signing** (formerly Trusted Signing), Microsoft's cloud signing service. The key stays in Azure; there is no certificate file to keep.

**Signing does not remove the SmartScreen warning at once.** Windows builds reputation from downloads over time. Signing puts a verified name on the warning and lets reputation carry from one release to the next.

## 2. Goals / non-goals

- **Goals:** signed and timestamped `clrsig.exe` (desktop), `clrsig-windows-amd64-setup.exe` (installer) and `clrsig-windows-amd64.exe` (CLI).
- **Non-goals:** Microsoft Store, MSIX, EV certificate, Linux signing, signing releases already published, signing the installer's uninstaller (see Risks).

## 3. Requirement review

- **Check first, before paying:** individuals can use public signing only in the **USA or Canada**. Organisations have a longer list of countries.
- **New dependencies** (needs the owner's approval): the GitHub Actions `azure/login` and `azure/artifact-signing-action`. No Go or frontend dependency, no file format change.
- **Cost:** about $9.99 a month (Basic, 5,000 signatures; we use 3 per release). Billing starts when the account is created and is not pro-rated.
- **Name shown to users:** the validated legal name. City, state and country are in the certificate; email and street are not.
- **Alternatives:**

| Option | Cost | Publisher shown | Why not first |
|---|---|---|---|
| Azure Artifact Signing | ~$120 a year | Your legal name | Recommended |
| SignPath Foundation (open source) | Free | "SignPath Foundation" | Every release needs manual approval; they ask for a verifiable reputation, which a young project may not have |
| OV certificate from a CA | $150–300 a year | Your legal name | Costs more; for people outside the USA and Canada |
| Microsoft Store (MSIX) | Free | Store publisher | A second package format and channel; does not sign our downloads |

## 4. Design

**Workflow.** A reusable `windows-sign.yml`, like `macos-sign.yml`, that also starts by hand and then publishes nothing. It has two jobs: the build has no signing rights, so the build tools and their packages cannot request a signature.

1. Build `clrsig.exe` (Wails) and the Windows CLI. The CLI build moves here from the Linux matrix, because signing runs only on Windows.
2. Sign both.
3. Build the installer with Inno Setup, so it contains the signed `clrsig.exe`.
4. Sign the installer.
5. Check all three with `Get-AuthenticodeSignature`: status `Valid` and a timestamp present.
6. Upload under the current artifact names. Checksums and Scoop are made later, from the signed files.

**Timestamp is required** (`http://timestamp.acs.microsoft.com`, SHA256): the certificates live only a few days, and an untimestamped signature expires with them.

**Sign-in to Azure** uses GitHub's OIDC token, so no password is stored. The signing job runs in a GitHub environment `signing`, limited to `main` and `v*` tags. Azure trusts only that environment. The identity may sign and do nothing else.

**Missing settings** fail the job. It never publishes unsigned files silently.

**Pinning:** the two Azure actions are pinned to a commit hash, because they run with signing rights.

## 5. Owner setup

Everything is done in a browser and a terminal; a Mac is fine. Keep the names in one place as you go.

### 5.1 Check eligibility and the billing account

1. Confirm you are in the USA or Canada. If not, stop and choose another option above.
2. In the [Azure portal](https://portal.azure.com), sign in with the Microsoft account whose email you will give for validation. Create a subscription if you have none (use Pay-As-You-Go, not a trial).
3. **Cost Management + Billing → your billing account → Properties.** The account type must be **Individual**.
4. There too, make the legal name and sold-to address match your government ID exactly. Validation copies them from here.

### 5.2 Register the provider

**Subscriptions → your subscription → Resource providers →** search `Microsoft.CodeSigning` **→ Register.** Wait until it shows *Registered*.

### 5.3 Create the signing account (billing starts here)

1. Search **Artifact Signing Accounts → Create**.
2. Resource group: new, `clrsig-signing`.
3. Account name: `clrsigsigning` (3–24 characters, unique across Azure; add a suffix if taken).
4. Region: the nearest one. Note its endpoint:

| Region | Endpoint |
|---|---|
| West US 2 | `https://wus2.codesigning.azure.net` |
| West US 3 | `https://wus3.codesigning.azure.net` |
| West US | `https://wus.codesigning.azure.net` |
| Central US | `https://cus.codesigning.azure.net` |
| East US | `https://eus.codesigning.azure.net` |

5. Pricing tier: **Basic**.

### 5.4 Prove your identity

1. Open the account → **Access control (IAM) → Add role assignment → Artifact Signing Identity Verifier →** assign it to yourself. Owners need it too.
2. Account → **Identity validations**. Choose **Individual** in the dropdown (it starts at Organization) → **New identity → Public**.
3. Pick the billing account. The form fills itself; check name and address against your ID.
4. Submit, then follow **Get verified here** to the ID checker (AU10TIX). Have ready: a passport or driving licence, a phone with **Microsoft Authenticator**, and possibly a utility bill or bank statement from the last three months.
5. In Authenticator: add the Verified ID, then present and share it.
6. Wait for **Completed**. Microsoft says 1 to 30 business days.

### 5.5 Create the certificate profile

Account → **Certificate profiles → Create → Public Trust**. Name: `clrsig-public`. Choose the validated identity. Leave street address off.

### 5.6 Create the identity GitHub signs in with

1. **Microsoft Entra ID → App registrations → New registration.** Name: `clrsig-github-signing`. No redirect URI. Register.
2. Note the **Application (client) ID** and **Directory (tenant) ID**.
3. The app → **Certificates & secrets → Federated credentials → Add credential → Other issuer**:

| Field | Value |
|---|---|
| Issuer | `https://token.actions.githubusercontent.com` |
| Subject | `repo:fuvito@15031995/api-workbench@1445115726:environment:signing` |
| Audience | `api://AzureADTokenExchange` |
| Name | `github-signing-environment` |

   The numbers are required: GitHub uses this form for repositories created after July 2026, and most guides still show the old one. Do **not** create a client secret.

4. Signing account → **Access control (IAM) → Add role assignment → Artifact Signing Certificate Profile Signer → User, group, or service principal →** search `clrsig-github-signing` → Review + assign.
5. Note the **Subscription ID** (Subscriptions page).

### 5.7 Set up GitHub

Done 2026-12-08, apart from the first step of the Azure setup that waits for validation: subscription (Pay-As-You-Go, Individual), provider, account `clrsigsigning` (West US 2, Basic), both roles, app `clrsig-github-signing` with its federated credential, the three secrets and three variables.

1. Done 2026-12-08: the environment `signing` exists.
2. Done 2026-12-08: it allows only branch `main` and tags `v*`.
3. In a terminal. The `secret` commands ask for the value.

```bash
R=fuvito/api-workbench
gh secret set AZURE_CLIENT_ID       --env signing -R $R
gh secret set AZURE_TENANT_ID       --env signing -R $R
gh secret set AZURE_SUBSCRIPTION_ID --env signing -R $R
gh variable set AZURE_SIGNING_ENDPOINT --env signing -R $R --body "https://wus2.codesigning.azure.net"
gh variable set AZURE_SIGNING_ACCOUNT  --env signing -R $R --body "clrsigsigning"
gh variable set AZURE_SIGNING_PROFILE  --env signing -R $R --body "clrsig-public"
```

Use your own endpoint and names if they differ.

### 5.8 Test

After phase 1 is built: `gh workflow run windows-sign.yml`.

| Error | Likely cause |
|---|---|
| **New identity** is greyed out | The Identity Verifier role (5.4) is missing |
| `No matching federated identity record` | The subject in 5.6 differs, or the job is not in the `signing` environment |
| `403 Forbidden` while signing | The signer role is missing, or the endpoint is not the account's region |
| Branch or tag "not allowed to deploy" | The rule in 5.7 step 2 |

### 5.9 Check on a Windows PC

Download from the release page **with a browser**, then:

1. File → **Properties → Digital Signatures** shows your name and a timestamp.
2. In PowerShell: `Get-AuthenticodeSignature .\clrsig-windows-amd64-setup.exe` says `Valid`.
3. Run the installer. A SmartScreen warning may still appear; it should name you, not "Unknown publisher".
4. Install, start the app, then check the installed `clrsig.exe` the same way.

## 6. Phasing and acceptance criteria

0. **Paperwork** (owner, 5.1–5.7). Done when validation is *Completed* and the GitHub environment is filled. Start early; this is the slow part.
1. **Build:** `windows-sign.yml`, not yet used by `release.yml`. Done when a hand-started run is green. Releases keep working while we wait for Microsoft.
2. **Release:** `release.yml` calls it, with `id-token: write` and `secrets: inherit` on that job, and drops its own Windows builds. Done when 5.9 passes on a published release.
3. **Documents:** say that Windows downloads are signed and what SmartScreen may still show.

## 7. Testing

- The hand-started run, then 5.9.
- A `doccheck` test, as for macOS: Windows downloads come only from the signing workflow, signing is timestamped, and the installer is built after the app is signed. The Wails and action version tests also read `windows-sign.yml`.

## 8. Documentation impact

`README.md`, `README-DEVELOPER.md`, `docs/guides/cli/getting-started.md`, `docs/process/release-process.md`, `docs/process/manual-steps.md`, the release changelog, the engineering changelog, B-035.

## 9. Risks

- **SmartScreen warnings continue** for some weeks or more. People have also reported them returning when Microsoft rotated its intermediate certificates.
- Identity validation can stall; some applicants report about a month.
- The uninstaller that Inno Setup puts on the PC stays unsigned. Signing it needs Inno to call a signing tool during the build; do it later only if users meet a warning on uninstall.
- If the subscription lapses, new releases cannot be signed. Files already timestamped stay valid.
- Renaming or transferring the repository changes the subject in 5.6.

## 10. Open decisions

None. See the decision log.

## 11. Decision log

- 2026-12-08: owner asked for Windows signing as the next step, with a document of detailed steps.
- 2026-12-08: owner chose Azure Artifact Signing.
- 2026-12-08: owner is eligible (individual, USA or Canada), approved `azure/login` and `azure/artifact-signing-action`, and the CLI is signed too.

## Sources

- [Set up Artifact Signing](https://learn.microsoft.com/en-us/azure/artifact-signing/quickstart)
- [Code signing options for Windows app developers](https://learn.microsoft.com/en-us/windows/apps/package-and-deploy/code-signing-options)
- [Artifact Signing pricing](https://azure.microsoft.com/en-us/pricing/details/artifact-signing/) (quotas; the price itself is from the page above)
- [Azure/artifact-signing-action](https://github.com/Azure/artifact-signing-action) and its [OIDC guide](https://github.com/Azure/artifact-signing-action/blob/main/docs/OIDC.md)
- [GitHub: immutable OIDC subject claims](https://docs.github.com/en/actions/reference/security/oidc)
- [SignPath Foundation conditions](https://signpath.org/terms)
