## Read before upgrading

**This release fixes two false passes, so runs that passed can now fail.** Details: [user guide](https://github.com/fuvito/api-workbench/blob/v0.16.1/apps/desktop/wails/help/user-guide.md), Troubleshooting, **Upgrading to 0.16.1**.

- **`run` and `bundle run`:** when a spec they are told to use (`--spec` or `specFile:`) cannot be loaded, **nothing is sent** and the exit code is `2`. Before, they warned, ran without the check and could pass.
- **GitHub Action, `command: run`:** the `spec` input was ignored. With `@v0.16.1` it is passed on and **replaces each scenario's `specFile`**. Remove `spec:` to keep the scenarios' own specs.
- **GitHub Action, `max-response-time-for`:** it now applies to `conform`, so slow operations can fail. With `run` it does nothing.

The desktop app still runs a scenario whose spec cannot be loaded, and shows the spec error beside the result.

## Also fixed

- `conform` called a dropped connection a timeout when the address contained `timeout`, and a TLS error when it contained `certificate`.
