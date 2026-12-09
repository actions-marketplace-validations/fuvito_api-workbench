# Changelog

What changed in each release, newest first. The About dialog shows this file (Release notes), and its first
entry is the version the app reports. One `## <version> — <date>` heading per release, one `- ` line per change.

## 0.28.8 — 2026-12-09

- New, on Windows: the installer, the portable app and clrsig.exe are signed with a publisher certificate (Azure Artifact Signing), so Windows shows the publisher's name and not "Unknown publisher". SmartScreen may still warn about a new, little-downloaded file for a while; More info, then Run anyway, continues

## 0.28.8-rc.1 — 2026-12-09

- Pre-release, to try the signed Windows downloads: the installer, the portable app and the clrsig.exe are signed with a publisher certificate (Azure Artifact Signing), so Windows shows the publisher's name and not "Unknown publisher". SmartScreen may still warn about a new, little-downloaded file for a while

## 0.28.7 — 2026-12-08

- New, on macOS: the desktop app and the clrsig downloads are signed and notarized by Apple, so macOS no longer blocks them as from an unidentified developer. A clrsig downloaded with a browser asks once for confirmation on its first start
- Changed, on macOS: the app's identifier is now com.clrsig.desktop, so layout choices such as panel sizes and seen tips start fresh once. Workspaces and files are unchanged
- Fixed, in the app: the start page fits a short window and no longer cuts off its top; recent workspaces show their full folder path, and one folder written two ways is listed once
- Fixed, in the app: the file properties on macOS and Windows name the release and the owner, not 1.0.0 and a placeholder
- Fixed: in a workspace reached through a linked folder, a spec that does not exist is reported as missing, not as outside the workspace
- Fixed, in the app: in a workspace reached through a linked folder, a new baseline file can be recorded
- Fixed: clrsig diff --against and conform --changed-against work for a spec reached through a linked folder, such as one under /tmp on macOS

## 0.28.6 — 2026-12-03

- Changed, in the app: a scenario run no longer sends a cookie back by itself; only a step that sets a Cookie header sends one, as in clrsig. A scenario that relied on the automatic cookie now needs a Set-Cookie extraction and a Cookie header (see the user guide)
- Fixed, in the app: stopping a dev server reopens the workspace that was open before it. The Demo Server cannot be started while another dev server runs
- Fixed, in the app: a passed assertion says what it checked instead of showing a bare tick
- Changed, in the app: specs up to 64 MB are listed and read, also by Start from a Spec, and a larger one is named as left out. A very large spec needs much memory
- Fixed: whole numbers above 9007199254740992 in the expected values of a JSON scenario file keep every digit; numbers read from a spec may still be rounded

## 0.28.5 — 2026-12-03

- New, in the app: Spec Report has its own page, with an icon in the left bar below Check Conformance and a sidebar listing the workspace specs. Choose a spec, paste an address or choose any file; nothing is sent to the API the spec describes
- Changed: Spec report on Check Conformance, and beside a scenario that could not start, now open that page. The report window and the link "Report on another file or address" are gone
- Changed: the left bar has one more icon. Hide it under Settings, Left bar; the Requests only and Contract Validation buttons there hide it too
- No change to clrsig

## 0.28.4 — 2026-12-03

- New, in the app: Report on another file or address, on Check Conformance, makes a spec report for a spec that is not in the workspace: paste its address, or choose any file with Browse (up to 64 MB). A large spec such as GitHub's could not be reported on in the app before
- Known: the spec lists of the app still leave out files over 4 MB, and Start from a Spec refuses more than 10 MB; the command line reads them
- No change to clrsig

## 0.28.3 — 2026-12-03

- New, in clrsig: validate --spec is a spec report. For a spec that is refused it lists every fault it finds in one pass (CS-SPEC-006), not only the first, and for any spec each wrong example or default, with the line where the operation, path or component starts. It may not find every fault at once: correct and run again
- New: possible problems, which may or may not be errors: a component nothing refers to, a success response without a schema, a secured operation without a 401 or 403. They are listed apart and change neither the verdict nor an exit code, also with --strict
- New: clrsig validate --spec <spec> --format html or markdown writes the report as a page
- New, in the app: Spec report, under the spec on Check Conformance and beside Details in Setup when a scenario could not start, with HTML and Markdown download
- Changed: the text and JSON of validate --spec have more findings and a count; exit codes are unchanged. Text lists 20 findings of each check, JSON all
- Changed: when only some operations get no answer, --write-baseline and Record as baseline still write the baseline, now keep the file's earlier entries for them, and warn naming them
- Fix: with --baseline read from a file, the entry of a probe that got no answer is no longer listed as fixed
- Fix: a secret value that is part of a variable name no longer mangles the name (***Token) in reports, explanations, baselines and the run log

## 0.28.2 — 2026-12-03

- Fix, please read: when a {{$function}} in an environment value could not be made, clrsig conform and Check Conformance reported it on an operation that did not use it, and sent the ones that did with the text {{$…}}, where a declared error status could pass. Now exactly the operations that use the value are not sent, and each names it
- Changed: --write-baseline and Record as baseline write nothing when no operation got an answer, leave the file that is there, and clrsig exits 2. Before, such a run was recorded and exited 0. Check a baseline recorded while a server was down
- Fix: with --baseline, the recorded violations of an operation that got no answer are no longer listed as fixed
- Fix: the Contract Validation Server sample showed ***Token for shopToken; its sample password is now one that is part of no name
- Fix: a published OpenAPI spec with a wrong example or default, or with two paths that differ only in a parameter name and share no method, is no longer refused. GitHub's spec was, so no scenario that named it ran. Both are reported as spec warnings (CS-SPEC-003, CS-SPEC-005). Please note: clrsig validate --spec now passes such a spec with warnings where it failed before; add --strict to keep failing
- Fix: Details in Setup showed a blank screen for a scenario that could not start, and the reason is now shown under the scenario's title as well
- Fix: a number of a million or more, or below 0.0001, is written in full. conform, generated requests and smoke scenarios could send a spec's example, default or enum value as 1e+06
- Fix, please read: in a JSON scenario file (and for 1.0e6 in YAML) an assertion with such an expected number gave the wrong result: eq failed a correct response, and ne passed although the response held that number. Results of such assertions can change with this release; the new result is the correct one
- What to do if a request or scenario file already holds 1e+06 in an address or body: it is not rewritten, so correct it or make it again
- Known limit: whole numbers above 9007199254740992 taken from a spec or a JSON scenario file still lose their last digits. In a JSON file, write such an expected value as text
- Changed, in the app: Copy AI Prompt now starts with links to this release's Format Spec and Example Scenario, followed by the instructions, and no longer pastes the two documents in. If your assistant cannot open web pages, use Download: that file holds the instructions and both documents
- For people who work on this repository: the example server (examples/server) now listens on this computer only

## 0.28.1 — 2026-12-03

- Fix: smoke scenarios (Start from a Spec, and clrsig init --smoke) write a path parameter in the style the spec declares: simple, label or matrix. 0.28.0 sent an array as 1%2C2%2C3 whatever the style, so a correct API refused the step. A value that cannot be written that way now leaves the operation out, with the reason
- What to do if 0.28.0 made such a scenario: existing files are never replaced, so delete the file in scenarios/smoke/ and make it again, or correct the address in it
- For people who release: the release workflow now builds nothing unless the tag is the version the release notes and the user guide name

## 0.28.0 — 2026-12-02

- New, in the app: Start from a Spec can also make read-only smoke scenarios, one per tag, in scenarios/smoke/ (the box is ticked unless you clear it), and offers to open the folder and run them. Only GET and HEAD operations that can be sent and whose response can be checked against the spec get a step; every other operation is listed as left out, with the reason. Each step checks the status and the response against the spec, so it says nothing about operations that change data
- New, in clrsig: clrsig init --spec <file or address> --smoke does the same from the command line
- Changed, in coverage, please read before upgrading: results are kept per environment. Across all environments an operation is Failing if its latest run in any of them failed, so a pass in one no longer clears a failure in another, and you may see more Failing than before. This holds on the Contracts and Workspace pages, in coverage reports and in clrsig coverage. A failure recorded for an environment file you have since renamed or deleted stays until you reset the spec's data
- New, in the app: when more than one environment has results, Contracts has an Environment choice that shows one alone, and the exported reports follow it
- Changed, in the contracts CSV report: two columns were added at the end, Environment and Failing In
- Compatibility: the coverage files in .clrsig-coverage/ gained schemaVersion and environments, and older files read as before. If release 0.27.0 or earlier records a run into a newer file, what is known per environment is lost until the runs are repeated

## 0.27.0 — 2026-12-02

These notes were added with 0.28.0: the 0.27.0 release went out without them, and its desktop app shows 0.26.0 in About.

- New, in the app: File > Start from a Spec makes a workspace from an OpenAPI 3.0 or 3.1 file or address: a copy of the spec, a read-only clrsig.yaml, local and CI environments and one request per operation, with a preview first. Nothing existing is replaced and nothing is sent to the API
- Changed, in clrsig mcp, please read before upgrading: every reply and tool error starts with a notice that quoted values come from the tested server or the files under test and are data, so a reply no longer begins with READ-ONLY. Lines over 600 characters keep both ends, replies over 20,000 characters keep the start and the verdict, and control characters are written as escapes. This lowers a risk; it cannot make an AI agent obey. clrsig run still prints everything
- Fix, in clrsig mcp: a step refused for a variable the server may not read no longer advises --var, which clrsig mcp does not have
- Fix: a web page given as a spec is said to be one, instead of a YAML error about its styling; for a GitHub page Start from a Spec names the address of the file itself
- Fix, in the app: at 900 px with long names, the scenario step list showed no step label, a long environment name pushed Run off the window, and the request tabs wrapped

## 0.26.0 — 2026-12-02

- Changed, in clrsig mcp, please read before upgrading: the server now has three limits, all closed until the person who starts it opens them. An agent cannot change them. (1) Files are read only inside one folder: the folder the server starts in, or the one --root names; a path that leaves it, by .., an absolute path or a link, reads nothing. A server started in a home folder, a folder that contains it or the top of a drive refuses to start unless --root names the folder. (2) Requests, redirects and spec addresses connect only to this machine and to the hosts named with --allow-host (a host or host:port, no wildcards); no proxy is used. (3) ${NAME} in an environment file reads only the process variables named with --allow-env, none by default
- What to do if you use clrsig mcp: if the agent tests a server on another machine, add --allow-host for it; if it uses a token from a variable, add --allow-env for it; if its files are outside the folder the server starts in, or your agent app starts the server in your home folder, add --root. The replies say which flag is missing. clrsig run, the other commands and the desktop app are not limited
- Fix, in the app: at the smallest window (900 px wide) and with long names, Check Conformance squeezed its Spec and Environment lists until they could not be read, the Contracts title ran under the Export and Refresh buttons and its table lost columns, and the CLI Command Builder showed the command one letter per line. These pages now stack their two columns when narrow, and the Contracts table scrolls sideways
- Changed, in the app: text that was faded by transparency (empty-state lines, Contracts counts and rows that are not covered, unchanged lines of a response comparison and others) is now readable in both themes, and the light theme's method colors are one shade darker, also in HTML reports
- Changed, in the app: the response bar's Copy button says Copy, two buttons got names for screen readers, and the text of the empty Contracts panel is shorter
- Docs: the MCP guide describes the three limits with a setup example for another machine; the screenshots were recaptured; a proposal for coverage per environment is written and not built

## 0.25.0 — 2026-12-02

- New, in the app: Settings has a section, Left bar, that chooses which of Requests, Scenarios, Check Conformance, Contracts and CLI Command Builder the left bar lists. Everything is listed by default. Four buttons tick the boxes for you (Everything, Requests only, Contract Validation, Spec Conformance); they are shortcuts, not modes. It changes only what the bar lists: nothing is switched off, a page you hid still opens from a link (its icon shows while you are on it), and Workspace, Settings and Help are always shown
- Changed, in the app: Settings is arranged in five groups, a list on the left (Appearance, Left bar, Network, Dev servers, Privacy) and one group at a time on the right, so it no longer needs scrolling in a small window and Save, Cancel and Reset are always in view. It opens on the group you used last, a group whose settings differ from the defaults has a dot, and Save opens the group that has a problem (a bad proxy address, a port in use) and shows it there. One Save and one Cancel cover every group
- Fix, in the app: Settings showed the light theme as modified from the default, because the dialog still counted dark as the default (the first-run theme has been light since 0.23.0). The dialog also grew taller than a small window once the Left bar section was added; both are fixed
- For people who work on the project: scripts/test_changed.py runs the tests the changed files can affect and --all runs everything; the macOS leg of the Action self-test in CI runs only when the Action's files change; GitHub Actions no longer start by themselves (only the release does, from a tag). No clrsig command, file format or the release files changed
- Docs: the user guide describes the Left bar section and the groups of Settings; the Settings picture shows the Network group

## 0.24.0 — 2026-12-02

- New, for Linux: a .deb package, clear-signal_0.24.0_amd64.deb, for Ubuntu 22.04 and newer (and Debian). sudo apt install ./clear-signal_0.24.0_amd64.deb installs the app as clear-signal with the libraries it needs, adds it to the application launcher with its icon, and installs the command-line program as clrsig; sudo apt remove clear-signal removes them. Tried in clean Ubuntu 22.04 and 24.04 containers, and on a real Ubuntu desktop: it installs, shows in the launcher with its icon, and the icon matches the window. Ubuntu 20.04 is not supported (its repositories lack WebKitGTK 4.1)
- New, for Linux: a .tar.gz, clear-signal-linux-amd64.tar.gz, with install.sh and uninstall.sh for other distributions. They install for one user under ~/.local without sudo and remove exactly what they installed. Both packages come with .sha256 files; they are not signed
- New, for people who build releases: a tag with a hyphen (such as v0.24.0-rc.1) publishes a pre-release that does not move the Docker latest tag, Homebrew or Scoop
- Changed, in clrsig: a file that is not there is named in clrsig's own words, such as scenario file not found: x.yaml (also spec, environment, request, bundle and export files), instead of the operating system's text, which differs between systems. The exit code is still 2
- Changed, in the app: in the dark theme, secondary text is a little lighter, and the left bar's Collapse label and the Dismiss buttons are easier to read. The dark theme is otherwise unchanged
- Changed, in the app: the request tree writes DEL, PATCH and OPT instead of cut-off names; Check Conformance lights orange in the left bar instead of the blue of Requests; the status bar says Environment before the selector, its pencil has a name for screen readers, and the workspace name has a folder icon; the Requests panel names its Import button
- Docs: the README and the user guide say how to install the app on Linux and what it needs. 0.24.0-rc.1 and 0.24.0-rc.2 were pre-releases of the Linux packages. No clrsig command or file format changed other than the wording above

## 0.24.0-rc.2 — 2026-12-02

- Pre-release, for trying the Linux packages. It is not the newest stable release: the documents, Homebrew, Scoop and the Docker latest tag stay on 0.23.0. The app and clrsig are otherwise as in 0.23.0
- Fix, for Linux: the .deb is published as clear-signal_0.24.0-rc.2_amd64.deb. For 0.24.0-rc.1 GitHub renamed it to clear-signal_0.24.0.rc.1_amd64.deb (it does not allow a ~ in a file name), which the check run after publishing did not expect. The package itself was fine; the version inside it is 0.24.0~rc.2. Nothing else changes since 0.24.0-rc.1

## 0.24.0-rc.1 — 2026-12-02

- Pre-release, for trying the Linux packages. It is not the newest stable release: the documents, Homebrew, Scoop and the Docker latest tag stay on 0.23.0. The app and clrsig are otherwise as in 0.23.0
- New, for Linux: a .deb package (clear-signal_0.24.0~rc.1_amd64.deb) for Ubuntu 22.04 and newer. sudo apt install ./clear-signal_0.24.0~rc.1_amd64.deb installs the app as clear-signal with the libraries it needs, adds it to the application launcher with its icon, and installs the command-line program as clrsig; removing the package removes them. Installing and starting were tried in clean Ubuntu 22.04 and 24.04 containers, not yet on a real desktop. Ubuntu 20.04 is not supported (its repositories lack WebKitGTK 4.1)
- New, for Linux: a .tar.gz (clear-signal-linux-amd64.tar.gz) with install.sh and uninstall.sh, which install for one user under ~/.local without sudo and remove exactly what they installed, for other distributions. Both files come with .sha256 files; they are not signed
- New, for people who build releases: a tag with a hyphen (such as v0.24.0-rc.1) publishes a pre-release that does not move the Docker latest tag, Homebrew or Scoop

## 0.23.0 — 2026-12-01

- New, in the app: the CLI Command Builder builds, checks and explains every clrsig command, not only run, conform and diff: validate, impact, the three coverage commands, the four bundle commands, generate, request, init (and its GitHub Actions workflow), config show and import. Each has fields in plain words, a check before anything runs, the command for bash, PowerShell and cmd, what it prints, and what its exit codes mean for a pipeline
- New, in the app: the commands are listed under headings (Run and check, Changes, Coverage, Files and setup), in the page and in the sidebar; the heading of the chosen command is open. Commands that need a workspace folder start with the open workspace. A closed Also exists section explains mcp and telemetry, which have no form, with a command to copy
- New, in the app: a command that deletes, replaces or sends for real shows a warning that does not stop you copying it: coverage reset, generate with the replace option, bundle import with overwrite, bundle export with secret values kept, bundle run and request
- Changed, in the app: a mistake that validate finds in a scenario is shown as a warning in the builder, not as an error that stops the command from being built, because finding mistakes is what validate is for. validate also no longer warns about a variable no environment defines: it sends nothing
- Changed, in the app: the Tips window no longer opens on the landing page; it opens the first time a workspace opens after the app starts (once per run), and its checkbox now says so. Help, Tips still opens it at any time
- Changed, in the app: the first time the app runs, the theme is light. Anyone who already chose a theme keeps it; Reset in Settings now returns to light
- Fix, in the app: a report file suggested for a coverage report in CSV format ended in .txt; it now ends in .csv
- Docs: the user guide lists the commands and the warnings; the builder's pictures show the real list of commands. No change to what any clrsig command does or to a file format

## 0.22.0 — 2026-12-01

- New, in the app: a Tips window opens when the app starts, with ten short highlights: what Contract Validation and Spec Conformance are, and things the app and clrsig can do, with commands to copy and parts of screenshots. The first time, the two purposes come first; after that the order is random. Tick "Don't show tips when the app starts" to stop it; Help → Tips… opens it at any time
- New, in the app: the Workspace page starts with "What do you want to do?": Contract Validation (no spec needed) and Spec Conformance as two equal cards, and a smaller Send a request. In a workspace with no scenarios, the first card offers Create your first scenario and Browse templates; in an empty one there is also an import. These buttons only open things: nothing is run, sent or imported
- Changed, in the app: the left bar shows names by default, with Check Conformance above Contracts, and Collapse leaves only the icons. A bar you collapsed stays collapsed
- Changed, in the app: the empty Contracts sidebar says that a scenario without a spec does not appear there, and that this is not a problem
- Fix, in the app: in the light theme, 19 text colors were too pale to read (for example a failed assertion in a scenario result, dismiss buttons, labels, and the Collapse label); all now have enough contrast. The dark theme is unchanged
- Fix, in the app: in the smallest window, the request URL field was cut off beside the wider left bar, and the buttons at the top of the Workspace page did not wrap
- Docs: the user guide lists the five tabs of the Help panel, and the Dev Servers, Check Conformance and troubleshooting text moved to their own sections

## 0.21.0 — 2026-11-30

- Changed, in the app: the Workspace page keeps a current result for each scenario in each environment. A pass in one environment no longer replaces a failure in another, and neither does a partial or cancelled run with nothing failed, or a run that sends nothing. It counts all logged runs, not the newest 500
- Read before upgrading (user guide, Troubleshooting, Upgrading to 0.21.0): older runs have no environment, and an older release shows a Not run entry as failed
- New, in the app: the Run Log shows each run's environment, a later starting step, cancel and Not run; opening a row shows where its requests went. A note after a run names an earlier failure, and says when the scenario or spec changed
- The run log now also hides the values of variables marked secret in the step errors, labels and titles it saves from now on
- Still true: Contracts Passing and Failing combine all environments, and both pages now say so

## 0.20.2 — 2026-11-30

- Fix, in the app: a scenario run with a chosen environment file that could not be parsed used the active environment instead, without saying so, and could pass against another system. Now nothing is sent and the result says which file and why
- Read before upgrading (user guide, Troubleshooting, Upgrading to 0.20.2): such a run, which could pass before, now stops
- Fix, in the app: the Run Log showed a scenario's latest saved steps under its older runs. Older rows now show their own summary; so do rows of results saved by earlier versions
- Fix: clrsig mcp now answers ping, answers a message it cannot read with an error, and names the argument a tool call is missing
- Still true: in the app, a later pass, also in another environment, replaces an earlier failure on the Workspace page and in Contracts Passing and Failing

## 0.20.1 — 2026-11-30

- Security fix, please upgrade if you use clrsig mcp: through it, a scenario step could attach any file the server's user could read, also with a GET and writes not allowed, and send it to any address. Affects 0.4.0 to 0.20.0
- Read before upgrading (user guide, Troubleshooting, Upgrading to 0.20.1): through clrsig mcp some file uploads now need --config
- Still true: a file inside the allowed folders can be sent to any address, and the tools do not yet limit the other files they read, where they send, or which process variables they use

## 0.20.0 — 2026-11-30

- Read before upgrading (user guide, Troubleshooting, Upgrading to 0.20.0): through clrsig mcp, run_scenario now sends only GET and HEAD unless writes are allowed
- run_scenario runs nothing when a step uses another method (a sign-in POST too), unless the server has --allow-writes, the call sets allowWrites and no project file says conform.readOnly. Up to 0.19.0 it sent whatever the scenario said
- Warning, also true of earlier releases: this does not make an AI agent safe. The tools do not yet limit files or destinations, so a GET can send a secret, or any file the server's user can read, to any address
- The app says why a scenario step was skipped; it said "previous step failed" for every skipped step

## 0.19.0 — 2026-11-30

- Read before upgrading (user guide, Troubleshooting, Upgrading to 0.19.0): clrsig validate now fails a scenario whose specFile does not exist
- New: the Contract Validation Server (Help, Dev Servers), a sample API with no spec, before and after a change, with scenarios that show what is caught and what is not
- A scenario run without a spec now says so, as information, in every report and the app; the JSON report has specUsed. The verdict and exit code do not change
- The app and documents describe the two purposes: Contract Validation (no spec needed) and Spec Conformance, for APIs you use and APIs you serve

## 0.18.0 — 2026-11-30

- Security fix, please upgrade if you use conform --setup or "Run a scenario first" in the app: a value that the setup scenario extracted from a server was read as a template. A server could answer with ${NAME} or {{name}} and be sent one of your process variables or environment values. Affects 0.9.1 to 0.17.0
- Read before upgrading (user guide, Troubleshooting, Upgrading to 0.18.0): runs that passed can now fail
- Fixes a false pass: a request that uses a ${NAME} that is not set is no longer sent. The step, operation or request fails and names the variable
- The user guide and the format spec say that failPolicy skip looks at the step before only

## 0.17.0 — 2026-11-30

- Read before upgrading (user guide, Troubleshooting, Upgrading to 0.17.0): JSON and JUnit results of a scenario run can differ
- Fixes a false pass: a scenario run that sent nothing (no steps, or all disabled or skipped) is now NOTHING CHECKED in every report, bundle run and the app. The exit code stays 0
- Fixes a false pass in the app: a scenario whose spec cannot be loaded is no longer run
- Every scenario report says which responses were not compared with the spec. The JSON reports start with reportVersion, clrsigVersion, outcome and counts
- Failed requests are explained, with what to check and a check ID: network failures now also in scenario steps and in the JSON, HTML, Markdown and JUnit reports; a value an earlier step did not extract; a Retry-After on a 429 or 503; and what a 401 shows about sign-in
- Fixes the Markdown and HTML Contracts exports saying that all quality signals are clear while operations were not covered
- Quality gaps count each operation once. The app shows one list of untriggered errors, marked where only 2xx was seen
- HTTP methods have the same colour on every screen and in the Contracts HTML report: GET is green and POST is blue
- The Demo Server's workspace has troubleshooting examples that show each explanation

## 0.16.1 — 2026-11-29

- Fixes a false pass: clrsig run and bundle run now send nothing and exit 2 when a spec they are told to use cannot be loaded. Until now they warned, ran without the spec check and could pass
- Fixes a false pass, please upgrade if you use the GitHub Action with command: run: the spec input was ignored, so a response that broke it could pass. It is now passed on, and replaces the specFile of each scenario, so a step that passed can fail (user guide, Upgrading to 0.16.1)
- The Action's max-response-time-for now works with conform. With run it no longer fails the step, and does nothing there
- conform no longer calls a network error a timeout or a TLS error because the address contains such a word

## 0.16.0 — 2026-11-29

- Read before upgrading (user guide, Troubleshooting, Upgrading to 0.16.0): results can differ in JUnit, JSON and through clrsig mcp
- Fixes, please upgrade if you use clrsig mcp: run_scenario could report PASSED without checking the spec. It ignored the scenario's own specFile, silently dropped a specFile it could not load, and did not load requestRef requests. A spec it cannot use is now an error and nothing is sent
- Fixes false passes: a conformance run that checked nothing was shown as passed in JSON, JUnit, HTML, Markdown and the app. HTML and Markdown also give the right verdict when a negative probe got no answer or a baseline accepted every violation
- The conform JSON report starts with reportVersion, clrsigVersion, outcome, filters and counts, and every conform report names the filters that limited the run
- The response panel says Not Sent or Cancelled instead of calling every failure a Network Error. A request that was not sent is not added to history
- A server name that cannot be found, a refused connection, a TLS or certificate problem and a timeout are explained, with what to check, in the response panel, clrsig request and the text report of run
- The conform timeout advice now says that the server may have received the request and acted on it
- A spec split across files is still not read, and the error now says to combine it into one file first
- The Demo Server's workspace has a request that times out, beside the slow one

## 0.15.0 — 2026-11-26

- Read before upgrading (user guide, Troubleshooting, Upgrading to 0.15.0): some runs that passed can now fail
- An unknown key in a request, scenario or environment file is refused, with the spelling probably meant. Keys of your own start with x-
- format: uri and format: hostname are now checked
- Negative probes: a refusal with a status that does not fit the fault now warns, and a 429 is reported as not checked instead of passed. With --fail-on warning, both fail the run
- Fixes saving from the visual scenario editor, which dropped an assertion's name and a step request's title and timeout, and wrote a list or object under expected as text. Compare scenarios saved with 0.14.1 or earlier with your version control
- Saving in the app keeps your x- keys
- --max-response-time-for also takes a tag or one operation
- GitHub pull request annotations for diff and bundle run (--format github)
- bundle run --workspace records coverage, and the bundle import dialog can copy its command
- What We Check opens as a searchable table, and the About dialog shows the release notes
- The Demo and Conformance Server workspaces include a clrsig.yaml

## 0.14.1 — 2026-11-26

- Fixes recorded coverage in 0.14.0: when a scenario named its spec with a ../ path and another file existed at that path beside the workspace, older coverage could move to that other spec. Coverage already moved is not moved back (see the user guide, Upgrading)

## 0.14.0 — 2026-11-25

- Read before upgrading (user guide, Troubleshooting, Upgrading to 0.14.0): some runs that passed now stop
- A value nothing defines is no longer sent: clrsig request, the request editor and Run folder. A secret still holding the CHANGE_ME of a bundle export counts as having no value, everywhere
- A request, scenario or environment file with a schemaVersion other than 1 is refused
- coverage quality --fail-on-gaps now fails when nothing was recorded, and a workspace folder that does not exist is an error
- Coverage is kept per spec file or web address. Older entries are renamed when first read; do not return to 0.13.5 on the same workspace
- Importing from Postman or Insomnia now lists what could not be converted, test scripts included
- The detailed command-line guide is complete: tasks, exit codes and troubleshooting

## 0.13.5 — 2026-11-25

- Security, please upgrade if you use clrsig mcp: the conform tool an AI agent calls sent every operation, DELETE included, and ignored a read-only project file. It is now read-only; writes need the new --allow-writes flag and allowWrites on the call, and a project with readOnly: true forbids them
- This does not limit the run_scenario tool, which sends whatever a scenario says
- The detailed command-line guide now has a page for every command

## 0.13.4 — 2026-11-25

- Fix, please upgrade: a scenario schema assertion could pass without reading the body (a status it did not know, a 2XX or 4XX range, a response with no schema or no JSON type). Without a spec file, a run that got a 500 could be reported as passed. It now passes only when the body was checked, so some runs that passed may now fail
- clrsig generate no longer replaces files that have other content: nothing is written unless --force
- Negative probes that send nothing say NOTHING CHECKED, OpenAPI 3.1 messages no longer repeat parts of a path, and a YAML schema written in a scenario can have nested keys
- Detailed command-line guide: a first-check walkthrough and pages for seven more commands

## 0.13.3 — 2026-11-25

- Fix, please upgrade from 0.13.2: with OpenAPI 3.1, a baseline could hide a new problem next to a recorded one, or report an unchanged response as new. The 0.13.2 note that baselines kept working was wrong. Each problem is now its own violation, in a stable order
- A baseline recorded with 0.13.2 may show more problems as new: it saved only the start of such a message. Read them before recording again, because some may be real ones that were hidden. Baselines from 0.13.0 and 0.13.1 keep matching what they recorded
- Security: a password written inside longer text (scheme://user:password@host, password=, Pwd=, token= and similar) is masked in reports, results and baselines. This does not find every secret; checks still use the real values. If a saved report or committed baseline holds a password, change it

## 0.13.2 — 2026-11-25

- Security, please upgrade: a response that did not match its schema was quoted in full in conform and run reports, CI logs, Check Conformance findings and some baseline files, so a token, a password or personal data sent by the API could be written there (scenario schema assertions kept the whole body even when they passed). Upgrading does not remove what is already written: check saved reports, CI logs, artifacts and committed baselines, and replace secrets that may be in them
- Reports now quote no whole body, object or schema; the one value at fault may be shown, and is masked when its field is named like a credential or it looks like a token. This is a set of rules, not a guarantee
- JSON scenario reports: "actual" is empty for schema assertions and masked for credential-named values, objects and lists; existing baselines keep working

## 0.13.1 — 2026-11-25

- Fix, a run that passed can now fail: --paths matched operations and negative probes against two different spellings of a path parameter, so /items/{id} selected no operation and /items/{{id}} selected no probe (reported as PASSED, 0 probes). Both spellings now select both, also in conform --list and Check Conformance; nothing selected before is lost
- Fix: a response-time limit for a path written as the spec writes it (--max-response-time-for /items/{id}=500) did nothing; it now applies

## 0.13.0 — 2026-11-25

- Behaviour change, a run that passed before can now fail: conform and Check Conformance treat an empty value as missing in the URL path, a bearer token, an API key and a basic user name. Before, GET /users/{id} with an empty id was sent as GET /users/, and a declared 400, 401 or 404 showed as passing. Such an operation is now "not sent" and its negative probes are skipped; an empty basic password, other empty values and clrsig run are unchanged
- clrsig conform --list shows every operation with the values its request needs and which are missing, without sending anything to the API (text or JSON)
- clrsig init --spec lists the values the spec needs in the new environment files, as comments with the operations that use each; credentials are marked secret. Existing files are not changed

## 0.12.0 — 2026-11-25

- One name per operation: conform reports (Markdown, HTML, JUnit, coverage lists), the baseline comparison, cumulative coverage and the Check Conformance page now write the path as your spec does (GET /users/{id}), as the text report already did
- JUnit: the test names of operations with path parameters change once, so a CI tool that keeps test history treats them as new tests
- JSON: path is unchanged and a new specPath field holds the spec's path, on each operation and coverage entry; baseline files keep working and are written as before
- The counts line of the text, HTML, Markdown and GitHub output shows operations that were never sent for lack of a value as "not sent", apart from "failed" (only when there is at least one; they still fail the run, and JUnit totals, JSON and exit codes are unchanged)
- The example server follows its own spec, so conform --negative passes against it (GET and POST /users now need its demo token), and the example scenarios show their step names and pass clrsig validate

## 0.11.1 — 2026-11-25

- GitHub Action, behaviour change for the subdirectory form: fuvito/api-workbench/clrsig-action was an old copy that ignored 18 inputs, read-only among them, so a workflow that asked to send only GET and HEAD still sent every request. It is now the same as the root Action; inputs it ignored take effect
- GitHub Action: the downloaded clrsig is checked against the SHA-256 published with the release, and the step fails if the checksum is missing or different (it catches a damaged or replaced download; it is not a signature)
- GitHub Action: the install script no longer needs bash 4, which the system bash on macOS does not have
- Fix: the guides told you to use fuvito/api-workbench@v1, a tag that does not exist; they now name the exact release
- clrsig init github-actions: the workflow asks only to read the repository (permissions: contents: read) and uses current versions of checkout and upload-artifact
- What We Check now says that a negative probe passes on any 4xx answer, not only the codes it names (CS-GAP-012)

## 0.11.0 — 2026-11-24

- Check Conformance now has Baseline: choose a baseline file and the violations recorded in it are accepted, only new ones fail the run, and the result shows what is known, new and fixed; Record as baseline saves a run (it asks before replacing a file, and is not available while tags or paths limit the run)
- Spec lint: clrsig validate --spec openapi.yaml checks the spec document itself (an operation without an operationId, a required property the schema does not declare, an example that breaks its format) and Check Conformance shows a Spec health region as soon as you choose a spec, because these are problems in the spec, not the server
- clrsig run --format github annotates each failed step on its line in the scenario file (conform already did this for the operation in the spec); the GitHub Action accepts format: github for run and spec for validate
- CONTRIBUTING.md, issue forms that ask for the check ID, a pull request template, and Report a problem in the About dialog
- No existing result or exit code changes in this release

## 0.10.0 — 2026-11-24

- Pull requests: clrsig conform --changed-against origin/main checks only the operations that are new or changed compared with the spec at that git ref (a change to a shared schema counts for each operation that uses it); nothing changed passes with NOTHING CHECKED. It follows the spec only, so keep a full run on your main branch
- clrsig conform --format github prints GitHub workflow commands: every finding appears on the pull request with the check ID in the title and, when the spec is a file in the repository, on the line of the operation
- Behaviour changes: a baseline entry for an operation that was not sent (a --tags, --paths, --read-only or --changed-against run) is no longer reported as fixed; --write-baseline is refused together with --tags, --paths or --changed-against, because it would drop the other entries: record a baseline with a full run
- clrsig validate --strict also warns when a scenario specFile does not exist and, with --env, about a ${NAME} the environment needs that no process variable sets; it reads request files a step references, which fixes a false "extraction nobody uses"
- Desktop: the Workspace page lists weak scenarios as information items; every finding has Copy as issue (check, operation, expected, got, why, fix, version); findings shown in the app now hide secrets that came back in a response, like the reports

## 0.9.1 — 2026-11-24

- Project file: a clrsig.yaml at the project root holds the defaults that repeat (spec, environment, base URL, conform options, scenarios, reports), so clrsig conform, run and validate work with no flags; a flag always wins, paths are relative to the file, it never holds secrets, and a command says on stderr when it used it. --config and --no-config choose or ignore it; clrsig config show lists what a command takes from it
- clrsig init creates the project file, a local and a CI environment and the starter folders, never overwriting anything; clrsig init github-actions prints a ready workflow (--write saves it)
- clrsig conform --setup <scenario> runs a login (or any scenario) first and makes what it extracts, such as a token, available to the generated requests, so secured operations are sent instead of reported as not sent. Check Conformance has "Run a scenario first" in Options
- clrsig validate --strict reports valid but weak scenarios (steps that check nothing, extractions nobody uses, with --env names nothing defines) as warnings that fail the check
- Desktop: the Workspace page has a Project file card and flags a project file that cannot be used; Check Conformance starts from the spec, environment, base URL and options in the file (it stays read-only until you tick Allow writes)
- GitHub Action: new inputs setup and strict; an empty spec or scenario input is no longer passed as an empty argument, so a clrsig.yaml in the checkout can supply it

## 0.9.0 — 2026-11-24

- Format checks (can turn a green run red): email, uuid, ipv4 and ipv6 values are now checked in responses and generated requests (date, date-time and byte already were); other formats are accepted as before. Adopt gradually with --write-baseline and --baseline
- Severity levels: every finding is a failure, warning or note; warnings are shown (WARN, PASSED with N warnings) but only fail the run with clrsig conform --fail-on warning (Action input conform-fail-on, MCP failOn, Fail on warnings on the Check Conformance page). No existing check is a warning yet
- Baselines now record the check (CS-RESP-005 ...) instead of the validator wording, so a clrsig upgrade no longer turns known violations into new ones. A baseline from 0.8.9 or earlier still works and says it is old; run --write-baseline once to upgrade it
- Every finding carries its check ID and severity in the JSON report and the desktop

## 0.8.9 — 2026-11-22

- clrsig conform: a --tags or --paths filter that matches nothing is now an error (exit 2) and a run that checked nothing says NOTHING CHECKED instead of PASSED
- Clearer findings: a 404 or 405 points at the route, a refusal shows the start of the server answer, a failed request names its real cause (timeout, dropped body, redirect loop), and a value rule names the rule and the bad value
- A scenario schema assertion shows a check ID with why and fix; a skipped step says why; with a baseline the headline reads PASSED with N known violations
- CLI Builder: markdown reports get a .md file name, browse buttons open where the field points, and Server address is filled from a running server

## 0.8.8 — 2026-11-22

- clrsig conform --max-response-time-for /reports=2000: a different response-time limit for the operations under a path prefix (also in the GitHub Action, the MCP conform tool and the Check Conformance page)
- Fixes the GitHub Action for repositories that have their own clrsig folder: it no longer writes the binary into the workspace

## 0.8.7 — 2026-11-22

- The MCP conform tool accepts maxResponseTime (milliseconds), like clrsig conform --max-response-time

## 0.8.6 — 2026-11-22

- Fixes a 0.8.5 regression: a response declared application/x-ndjson (or another type that only contains "json") is no longer read as one JSON document and reported as invalid; application/json and +json types are still checked strictly
- A valid OpenAPI document with an XML example string no longer fails to load (exit 2); examples for media types that are not JSON are not checked against the JSON schema
- The "no credentials" negative probe now also removes an API key sent in a cookie, so a correct server no longer fails it

## 0.8.5 — 2026-11-22

- A failed extraction (a JSONPath or header that is not in the response) now fails the step and the run (exit 1). Before, the run exited 0 with PASSED next to "1 failed"
- conform now rejects a JSON response body that is not strictly valid: bytes that are not UTF-8, or text after the JSON value
- jsonpath assertions and extractions keep an integer above 2^53 exactly, write numbers in full (1234567, not 1.234567e+06), and see every value of a repeated header (joined with a comma)
- A number beyond a 64-bit float (1e400) has its own finding (CS-RESP-015); the --negative summary says FAILED when probes got no answer

## 0.8.4 — 2026-11-22

- A scenario step whose {{name}} has no value is no longer sent with the braces in the URL: it fails with "not sent: no value for {{name}}", like an operation in clrsig conform. A scenario that relied on a literal {{...}} being sent now fails
- clrsig run --seed N now gives the same random values however the scenario path is written (relative, absolute, another folder, a copy under another name); the values come from the seed and the scenario title. The values a given seed produces differ from 0.8.3
- TRACE operations in an OpenAPI 3 spec are now generated and checked by conform like the other methods (--read-only lists them as skipped)

## 0.8.3 — 2026-11-22

- A bad {{$function}} in a scenario step now fails only that step (it is not sent and the error is shown); the other steps run as their fail policy says, and clrsig run exits 1 instead of 2. A mistake in the scenario variables still stops the scenario before any request
- A writeOnly property in a response is now reported as its own finding (write-only-property, check CS-RESP-011) with why and how to fix, instead of a generic one without a check ID

## 0.8.2 — 2026-11-22

- Contracts now records the response time of every operation a run got an answer for: the last one and the slowest ever. They show in the operation table (Last / slowest) and in the CSV, Markdown and HTML exports (Last ms, Slowest ms), so a run that gets slower can be seen. Data written before this shows a dash

## 0.8.1 — 2026-11-22

- clrsig conform --max-response-time <ms>: fail an operation whose response is slower than the limit. The response is still compared with the spec. Also in the Check Conformance page (Slowest acceptable response), the CLI Command Builder and the GitHub Action (max-response-time)
- Limits are wall-clock: leave a margin, a busy machine is slower

## 0.8.0 — 2026-11-22

- New assertion type duration: fail a step that answers slower than a limit (type: duration, operator: lt, expected: 500 milliseconds). In the step editor: Assertions, type duration. A scenario that uses it cannot be read by an older clrsig
- Limits are wall-clock: leave a margin, a busy machine is slower

## 0.7.4 — 2026-11-22

- Behaviour change: clrsig coverage quality exits 0 when it finds gaps (they are signals); add --fail-on-gaps to fail on them
- Every finding in conform reports (JSON checkId, --explain text, the Check Conformance page) carries the ID of its check in What We Check (for example CS-RESP-005)
- Clearer findings: a oneOf / anyOf mismatch, an empty body, a body that is not JSON and a type mismatch at the root each have their own kind; a text value where a number is declared names the field, the variable and the declared type; a failed dynamic function is not reported as a missing value
- conform prints the spec server as the base URL when none is given

## 0.7.3 — 2026-11-22

- clrsig conform --negative: --tags and --paths now limit the probes to the selected operations; the JSON and JUnit reports list the probes (a failed probe fails them); a required header is probed (one request without it); every branch of a oneOf or anyOf body is probed
- An operation whose authentication is optional is no longer probed with "no credentials"
- A response longer than the 50 MB read limit is reported as cut off (with the size the server announced) instead of as a JSON syntax error

## 0.7.2 — 2026-11-22

- Fix: a spec that lists its servers (servers: [{url: https://host/v1}]) is now matched by path, so responses are compared with it. Before, such a spec matched nothing, every response passed unchecked and coverage showed 0%
- Fix: a run report says when responses were not compared with the spec and why
- Generated requests now carry the credentials of the security scheme an operation names (basic and API key as well as bearer), required cookie parameters, array query parameters written by style and explode, schema-level and OpenAPI 3.1 examples as bodies, and form and multipart fields
- Runs that passed only because nothing was compared can now fail. Record the current state with clrsig conform --write-baseline and adopt the rest gradually

## 0.7.1 — 2026-11-21

- Fix: the GitHub Action in 0.7.0 could not run (action.yml contained a stray character that made it invalid YAML). Use fuvito/api-workbench@v0.7.1; the desktop app, the CLI binaries, the Docker image and the Scoop and Homebrew packages of 0.7.0 were not affected
- A test now loads action.yml, checks that it is valid YAML with the inputs its scripts read, and runs bash -n on every script

## 0.7.0 — 2026-11-21

- Every rail icon works the same way: Workspace, Requests, Scenarios, Contracts, Check Conformance and CLI Command Builder each open a sidebar, and clicking an icon brings back the tab you last had open under it (for this session). Clicking the lit icon collapses the sidebar; clicking a tab lights its icon and never opens or closes the sidebar, so a collapse you chose is kept
- Workspace sidebar: an environment selector (the same choice as the status bar) with where it came from, the Needs attention list (click an item to see its card on the Workspace page), and counts of requests, scenarios and specs. It reads the same snapshot as the Workspace page, so the two always agree
- Check Conformance sidebar: the workspace's specs and environments (click one to fill the matching field on the page), the choice marked, and a Last result card. CLI Command Builder sidebar: the commands with their goals; click one to select it on the page
- A scenario result explains each spec violation the way the Check Conformance page does: what the spec expected, what came back, where, in the spec, why it fails and how to fix it (the validator's own text is under Technical detail)
- Behaviour change: the Check Conformance page reads spec and environment files only from the open workspace (symbolic links are resolved), and says to copy a file into the workspace when it is not there. A spec that scenarios reach through a link out of the workspace is shown as outside
- Dev servers: the Demo and Conformance Servers no longer send CORS headers and refuse requests that are not addressed to localhost or that come from another website; a second running copy of the app no longer loses its temporary workspace when you start a dev server
- GitHub Action: inputs for the newer conform and diff flags (fail-on, against, read-only, negative, explain, baseline, write-baseline, tags, paths, request-timeout, var, report); inputs are passed as environment variables so a value cannot change what runs
- One name per feature (Check Conformance, CLI Command Builder, Contracts) and tabs carry the rail's icons instead of three-letter codes; the request URL field keeps a usable width, with the timeout and redirect options wrapping under it
- CLI Command Builder opens without a red error, unselected choices look clickable and the explanation stacks under its term; the Check Conformance Base URL hint waits for a spec; Settings shows Automatic for the dev server ports; a dismissed Workspace reminder stays dismissed

## 0.6.0 — 2026-11-21

- Workspace page: the first item in the rail, opened when you open a workspace. It shows the active environment and where that choice came from, the specs your scenarios use, the last results, and a Needs attention list (no environment, unset ${NAME}, missing spec or request file, broken scenario), each with a fix
- Check Conformance page in the desktop app: safe-by-default (reads only) spec conformance runs with four totals, a failure-first report, negative probes, export and an optional Contracts coverage record; Help → Dev Servers adds a Conformance Server with deliberate defects
- More accurate response checks (behaviour change): the status, Content-Type and declared headers are now compared, not only the body; CI that was silently green can turn red. Adopt gradually with clrsig conform --write-baseline / --baseline
- Every failure says what, where, why and how to fix it (--explain, HTML, Markdown, JUnit, JSON); operations with a missing value are reported as not sent instead of being sent with a placeholder
- Generated requests are valid by default: typed required-only bodies, and required query and header parameters become {{placeholders}}; clrsig conform --read-only
- Dynamic values and scenario variables ({{$guid}}, {{$randomInt}}, {{$calc}}, --seed), the CLI Command Builder, running scenarios from folders, --report, --var, markdown output, Postman/Insomnia import
- Secret values are masked in every report; ${NAME} in environment files is now expanded from the process environment
- What We Check catalog in the Help panel: every check, its ID, and the known gaps
- Fix: a valid XML (or other non-JSON) response is no longer reported as a violation; it is listed as not checked
- Fix: clrsig impact now matches steps whose URL path contains a {{placeholder}}
- The conformance text report shows the spec path, and a dead server gives one clear line instead of one error per operation; the page shows the run verdict and says when no operation was reached
- The rail follows your tabs: switching tabs lights the matching rail icon and shows or hides the sidebar; opening a workspace shows the Workspace tab first, then the first request
- Demo Server workspace now includes its spec and passes a read-only conformance check out of the box; its scenarios and the conformance run share one Contracts card
- Contracts: each card shows where its spec comes from, and a spec named by a relative path can be opened and exported
- Fix: Run All no longer runs folders as scenarios, and the Scenarios panel no longer shows a scrollbar when its few items fit
- Fix: the Docker image reports its version; DeleteFolder and workspace path checks are stricter
- Known: builds are not code-signed yet, so Windows SmartScreen and macOS Gatekeeper warn on first run

## 0.5.0 — 2026-11-17

- HTML reports: --format html for run, conform, diff and bundle run — one self-contained file you can open in a browser or keep as a CI artifact
- Fix: --spec on run, bundle run and bundle validate now resolves from the current directory (it was resolved against the scenario folder, silently skipping schema validation and coverage)
- Docs aligned with the code: all CLI commands documented, output formats table, corrected retry/timeout notes

## 0.4.0 — 2026-11-17

- Bundle import/export — a whole workspace (environments, requests, scenarios) as a single YAML/JSON file
- clrsig bundle run|validate|import|export — run scenarios straight from a bundle file
- Help panel: Example Scenario and AI Prompt tabs with Copy and Download
- clrsig impact command and MCP server over stdio
- clrsig conform --negative — negative-path conformance checks
- Coverage quality indicators in CLI and desktop UI; Contracts tab export to CSV, Markdown and PDF
- Fix: blank page when a scenario run exercised no spec operations
- Broad Go and frontend test coverage; several bugs found and fixed along the way

## 0.3.0 — 2026-11-13

- Ctrl+P quick open — fuzzy-search all request files in the workspace
- Env-var autocomplete — typing {{ in URL bar or value fields shows available variables
- Collapsible response panel — collapse to a narrow strip to give the editor more room
- Tab overflow — gradient fade indicators and active-tab auto-scroll when tabs exceed bar width
- Empty states for Explorer, Scenarios, and History panels
- Auto-open first request when a workspace is opened
- Switching workspaces closes the previous workspace and all its tabs

## 0.2.0 — 2026-11-09

- Inno Setup Windows installer with Start Menu and optional Desktop shortcut
- clrsig conform: cross-run coverage aggregation via history.db — cumulative view shows operations never covered across all runs
- clrsig conform: request validation (violations reported separately from response violations)
- clrsig diff --format junit: breaking changes become JUnit <failure> elements for PR annotation
- Homebrew tap (brew tap fuvito/api-workbench && brew install clrsig)
- Scoop manifest (scoop bucket add + scoop install clrsig)
- Docker image published to ghcr.io on every release
- GitHub Actions Marketplace: uses: fuvito/api-workbench@v1
- clrsig --version via cobra Version field set by build ldflags
- os.Exit refactored out of cobra handlers (exitError sentinel)
- Demo GIF regenerated automatically by CI on every tape/CLI/core change

## 0.1.0 — 2026-11-04

- Multi-tab request editor with drag-to-resize panels
- Workspace management — collections as YAML/JSON files
- Inline rename and delete for requests and folders
- Environment management with variable interpolation ({{var}})
- Full HTTP execution with DNS/TCP/TLS/TTFB/transfer timing breakdown
- OpenAPI 3.0/3.1 spec import — generates request collections automatically
- Scenario engine: multi-step execution, variable extraction, assertions
- CLI — clrsig run for scenario execution in CI/CD pipelines
- Request and execution history via SQLite
- Settings: theme, font size, timeout, proxy URL, TLS skip-verify
- Cross-platform release builds (Windows, macOS, Linux) via GitHub Actions
