# Linux packages: install the desktop app like an app

**Status:** In progress (accepted 2026-12-02; phase 1 done; phase 2 built and tested in containers, not yet released; the first release with packages is to be a pre-release tag)

## Summary

On Linux the release ships the desktop app as one bare executable, `clrsig`. The owner downloaded it on Ubuntu, made it executable and ran it, and said there should be a better way. Today there is no menu entry or icon, nothing says that the app needs the WebKitGTK library, and nothing installs, upgrades or removes it. The README also points Linux users at the wrong file (see "What exists").

**Proposal:** ship two more Linux files with each release, built by the existing release workflow: a **`.deb` package** (Ubuntu, Debian, Mint: `sudo apt install ./clear-signal_X.Y.Z_amd64.deb` gives the dependency, a launcher entry with an icon, and a clean uninstall) and a **`.tar.gz`** with an install script for other distributions. First fix the README, which costs nothing and does not wait for the packages.

## Goals / non-goals

- **Goal:** on Ubuntu, one command installs the app with the library it needs, shows it in the application launcher with its icon, and one command removes it.
- **Goal:** a test that installs the package on a clean Ubuntu and starts the app, so a broken package is found by CI, not by a user.
- **Goal:** the README names the right file and the one requirement.
- **Non-goal:** an APT repository or a PPA (updates through `apt upgrade`): the packages are downloaded from GitHub Releases, and an update is a new download. A repository needs signing keys and hosting, which is a separate decision.
- **Non-goal:** AppImage and Flatpak. They are listed in the decisions and left for evidence that someone needs them.
- **Non-goal:** any change to the app, the CLI or a file format; Windows and macOS packaging.

## Requirement review

- **Consistent with `CLAUDE.md`:** distribution stays GitHub Releases, built by GitHub Actions. No change to the Go core, the app or the CLI. `dpkg-deb` is part of the Ubuntu runner and is a build tool, not a project dependency, so the locked stack is unchanged. Packaging is not on the out-of-scope list.
- **Larger than it looks:** it changes the release workflow and the list of release files, so it needs a release to try, and the workflow cannot be fully tested without a tag. The proposal answers that with a packaging script that CI runs on every push against a stand-in binary, and a pre-release tag for the first real build (decision 6).
- **Evidence it is needed:** one person, the owner, on Ubuntu; and no users yet (2026-11-26). Linux is also where the CLI is most used. The cost is moderate and the first step (README) is free.
- **A smaller alternative:** only fix the README, add the library requirement and a copy-paste `.desktop` file to the docs. It would remove the wrong file name and the missing-library surprise but not the manual setup.
- **Product consistency:** the desktop file and the CLI are different programs with the same name today; the packages must not make `clrsig` on the command line mean the desktop app (decision 2).

### What exists (read 2026-12-02)

- `release-linux` builds `wails build -platform linux/amd64 -tags webkit2_41` on `ubuntu-latest` after installing `libgtk-3-dev` and `libwebkit2gtk-4.1-dev`, and uploads `apps/desktop/wails/build/bin/clrsig`. The release file list (`release-process.md`) names it `clrsig (desktop, Linux)` and the CLI `clrsig-linux-amd64`.
- **The README's download table says Linux is `clrsig-linux-amd64`. That is the CLI binary, not the desktop app.** A Linux user who follows the README gets the command-line program.
- The app icon source is `apps/desktop/wails/build/appicon.png`; the app's name is "Clear Signal" and its output file name `clrsig` (`wails.json`).
- Homebrew and Scoop install the CLI only. No Linux desktop file, icon, package or install script exists in the repository.
- The app is linked against WebKitGTK 4.1 (the build tag `webkit2_41`), so it needs `libwebkit2gtk-4.1-0` at run time. Whether Ubuntu 20.04 can run it is not known; its repositories carry WebKitGTK 4.0. The packages state a supported minimum and the container test shows it (decision 5).

## Design

### The `.deb`

- **Name and files:** package `clear-signal`, file `clear-signal_X.Y.Z_amd64.deb`.
  - `/opt/clear-signal/clear-signal`: the desktop app.
  - `/usr/bin/clear-signal`: a link to it, so the app starts from a terminal.
  - `/usr/share/applications/clear-signal.desktop`: name, comment, `Exec`, `Icon`, `Categories=Development;`.
  - `/usr/share/icons/hicolor/<size>/apps/clear-signal.png`: from `appicon.png`, in the sizes the source allows.
  - Optionally (decision 2) `/usr/bin/clrsig`: the CLI from the same release.
- **Control file:** `Depends: libgtk-3-0, libwebkit2gtk-4.1-0`, `Architecture: amd64`, the release version, maintainer, homepage. No `postinst` or `prerm` scripts: nothing runs as root during install or removal beyond `dpkg` copying and deleting the files.
- **Why not `clrsig`:** the app is installed as `clear-signal` so that `clrsig` stays the command-line program, whether it came from Homebrew, the release or this package.

### The `.tar.gz`

`clear-signal-linux-amd64.tar.gz` holds the app, the icon, the `.desktop` file, `install.sh`, `uninstall.sh` and a short README. `install.sh` copies the files under `~/.local` (no `sudo`), fills the absolute path into the `.desktop` file, and prints the library the user must install if `ldd` shows it missing. `uninstall.sh` removes exactly what it installed. Nothing is run at install time except these two scripts, which are plain shell the user can read.

### Build

A script, `scripts/package-linux.sh <binary> <version> <outdir>`, builds both files with `dpkg-deb` and `tar`. The release job calls it after `wails build` and uploads the two files, and the `publish` job adds checksums as it does for the others. The same script runs in CI against a stand-in executable, so the package structure is tested on every push without a Wails build.

### Security

- Packages hold no maintainer scripts; install adds files only. The `.tar.gz` scripts only write under the user's home.
- Files are not signed (there is no APT repository); each has a `.sha256` file like the other downloads. The README says to check it, and says plainly that the `.deb` is not signed.
- Nothing is downloaded at install time.

## Phasing and acceptance criteria

| Phase | Delivers | Done when |
|---|---|---|
| 1 | README: the right Linux file name, the WebKitGTK requirement and the minimum Ubuntu; the same in the user guide's install section | A reader on Ubuntu gets the desktop app from the README; docs tests pass |
| 2 | `scripts/package-linux.sh`, the `.deb` and `.tar.gz` in the release workflow, checksums, the container test | On a clean Ubuntu 22.04 and 24.04 container, `apt install ./clear-signal_*.deb` succeeds, `ldd` shows no missing library, the `.desktop` file validates (`desktop-file-validate`), the app starts under a virtual display and stays up for 10 seconds, and `apt remove` leaves none of its files. The owner confirms the launcher entry and icon on a real Ubuntu desktop |
| 3 | Decide on AppImage or Flatpak on evidence | Someone asks, or the packages do not fit a distribution people use |

Phase 1 can go out alone. Phase 2 is the next release's content; it should first go out as a pre-release (decision 6).

## Testing

- **CI, every push:** run `package-linux.sh` on a stand-in binary; check the control file, the file list and permissions, `desktop-file-validate`, and that `install.sh` followed by `uninstall.sh` leaves a temporary home as it found it.
- **Release, after publishing:** extend the smoke workflow: in clean Ubuntu 22.04 and 24.04 containers, install the published `.deb` with `apt`, check the files, start the app under `xvfb` and see that it is still running after 10 seconds, remove it.
- **By hand, once, on the owner's Ubuntu:** install, find the app in the launcher with its icon, open a workspace, uninstall.
- **Not tested:** other distributions for the `.tar.gz`; Wayland and X11 differences; window-manager icon matching.

## Documentation impact

README (download table and Linux note), the user guide's installation section, `docs/process/release-process.md` (the list of release files: two more, plus checksums, and the smoke checks), `docs/process/manual-steps.md` if it lists release files, the engineering changelog, the backlog and, at release, the release notes. No format specification change.

## Risks

- **A package that installs but does not start** (a missing library, a Wayland problem). Guard: the container test and the one manual test; the README keeps the bare binary as a fallback.
- **The icon or launcher entry does not match on some desktops.** Not found by the container test; found by the owner's check on Ubuntu. Low impact.
- **Two things called `clrsig`.** The `.deb` installs the app as `clear-signal` for that reason; decision 2 keeps the CLI optional in it.
- **Unsigned packages.** A user cannot verify the origin except by the checksum from the same release page; stated in the README.
- **The release workflow breaks.** The packaging step runs after the build and fails the release job if the script fails; the pre-release tag lets it fail where it costs little.
- **Support burden of more files.** Two files, one script, one test.

## Open decisions

| # | Question | Recommendation |
|---|---|---|
| 1 | Ship a `.deb` and a `.tar.gz` now; AppImage and Flatpak later, on evidence | **Yes** |
| 2 | Does the `.deb` also install the CLI as `/usr/bin/clrsig`? | **Yes:** one install gives both, and the app has its own name `clear-signal` |
| 3 | Fix the README now, apart from the packages | **Yes,** it is a wrong file name |
| 4 | No APT repository or PPA for now | **Yes;** revisit when there are users who want `apt upgrade` |
| 5 | Supported minimum: Ubuntu 22.04 and newer, found by the container test (not Ubuntu 20.04, unless the test shows it works) | **Yes** |
| 6 | The first release with packages goes out as a pre-release tag (for example `v0.24.0-rc.1`) | **Yes** |
| 7 | Package name `clear-signal` and install path `/opt/clear-signal` | **Yes** |

## Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-12-02 | Asked for a better way than a bare executable on Linux; runs Ubuntu; proposal requested | Owner |
| 2026-12-02 | "Go with Linux" (the owner, on Ubuntu, after testing 0.23.0 on Windows): read as accepting the recommendations of all seven decisions; phase 2 built. Tested in clean containers with the released v0.23.0 binaries: Ubuntu 22.04 and 24.04 install the `.deb` with its dependencies, `clrsig` reports v0.23.0, the app stays running 12 seconds under a virtual display, and removal leaves no file; **Ubuntu 20.04 refuses the install** (`libwebkit2gtk-4.1-0` is not available there), so the minimum is Ubuntu 22.04 (decision 5). Not yet tried on a real Ubuntu desktop (launcher entry and icon) | Owner, Claude |
