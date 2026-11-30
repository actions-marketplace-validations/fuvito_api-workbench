## Read before upgrading

**This release fixes results that looked better than they were.** Details: [user guide](https://github.com/fuvito/api-workbench/blob/v0.16.0/apps/desktop/wails/help/user-guide.md), Troubleshooting, **Upgrading to 0.16.0**.

- **`clrsig mcp`:** `run_scenario` could report PASSED without checking the spec. Run such scenarios again. A spec it cannot use is now an error.
- **JUnit:** a `conform` run that checked nothing now has a case with an error, even where the command exits 0, so a pipeline that fails on JUnit errors can start failing.
- **JSON:** `passed` is `false` when nothing was checked. Read the new `outcome` field.

## Fixed

- A conformance run that checked nothing was shown as passed in JSON, JUnit, HTML, Markdown and the app.
- HTML and Markdown gave the wrong verdict when a negative probe got no answer, or a baseline accepted every violation.
- The response panel called every failure a Network Error. It now says **Not Sent** or **Cancelled** where that is so.
- The `conform` timeout advice now warns that the server may have received the request and acted on it.

## New

- Plain explanations of a name that cannot be found, a refused connection, a TLS or certificate problem and a timeout, in the app, `clrsig request` and the `run` text report.
- A versioned `conform` JSON report, and the filters named in every `conform` report.
- A spec split across files is still not read; the error now says to combine it first.
- The Demo Server's workspace has a request that times out.
