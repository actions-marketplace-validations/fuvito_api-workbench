package clispec

var specExts = []string{".yaml", ".yml", ".json"}

var reportFormats = []string{"text", "json", "junit", "html", "markdown"}

const (
	formatHelp = "How the report is written. text is for people reading a terminal or a CI log; " +
		"json is for scripts; junit is for CI test dashboards and pull-request annotations; " +
		"html is a single page you can open in a browser or keep as a build artifact; " +
		"markdown is for pull-request comments and the GitHub job summary."
	reportHelp = "name=file, repeatable: also write a report in another format from the same run, " +
		"for example junit=reports/run.xml, so you do not have to run twice."
	outputHelp = "Write the report to this file instead of the screen. Missing folders are created. " +
		"Nothing is written to disk unless you set this."
	envHelp = "Variables used by {{placeholders}} in your requests, such as baseUrl and tokens. " +
		"Values written as ${NAME} are read from the machine's environment variables when the command runs."
)

var catalog = []Command{
	{
		Name:    "run",
		Section: SectionRun,
		Sends:   true,
		Goal:    "Run scenarios (a file or a whole folder)",
		Summary: "Runs scenario files step by step: sends each request, extracts values, and checks every assertion. Give it one file, several, or a folder to run everything inside it.",
		When:    "To check a workflow such as login → create → fetch → delete, or a whole suite, locally or as a CI gate.",
		Inputs: []Input{
			{
				// The name is kept for compatibility; the input takes a file or a folder.
				Name: "scenario-file", Positional: true, Required: true,
				Kind: KindPath, Role: RoleScenario, Accepts: specExts,
				Label: "Scenario or folder",
				Help: "A scenario file, or a folder to run every scenario inside it (and in its sub-folders, unless " +
					"you turn that off). All scenarios are read first, and nothing runs if one of them is broken. " +
					"With several scenarios you get one combined report and one exit code. Other files in the folder " +
					"(environments, requests, specs) are skipped and listed.",
				Example: "scenarios/",
				Group:   GroupEssential,
			},
			{
				Name: "env", Short: "e",
				Kind: KindFile, Role: RoleEnvironment, Accepts: specExts,
				Label:   "Environment",
				Help:    envHelp,
				Example: "environments/ci.yaml",
				Group:   GroupEssential,
			},
			{
				Name: "spec", Short: "s",
				Kind: KindFileOrURL, Role: RoleSpec, Accepts: specExts,
				Label: "OpenAPI spec",
				Help: "The OpenAPI document to validate responses against. A relative path is relative to the folder " +
					"you run the command from. A specFile: written inside the scenario is relative to the scenario file, " +
					"and this option overrides it.",
				Example: "openapi.yaml",
				Group:   GroupEssential,
			},
			{
				Name: "coverage", Kind: KindBool, Default: "false",
				Label:    "Coverage report",
				Help:     "After the run, list which operations of the spec the scenario exercised and which it never reached.",
				Requires: []Requirement{{Input: "spec", Or: ImplicitScenarioSpec}},
				Group:    GroupEssential,
			},
			{
				Name: "workspace", Short: "w",
				Kind: KindDir, Role: RoleWorkspace,
				Label: "Accumulate coverage in workspace",
				Help: "Record this run's coverage in a workspace so it appears on the desktop Contracts page and in " +
					"clrsig coverage. Coverage builds up across runs.",
				Example:  ".",
				Requires: []Requirement{{Input: "spec", Or: ImplicitScenarioSpec}},
				Group:    GroupAdvanced,
			},
			{
				Name: "seed", Kind: KindInt, Default: "0",
				Label: "Seed for random values",
				Help: "Random and dynamic values ({{$randomInt 1 9}}, {{$guid}}, …) are generated from a seed. Leave this at 0 for a " +
					"fresh random seed each run (it is printed in the report); give a number to replay a run exactly.",
				Example: "12345",
				Group:   GroupAdvanced,
			},
			{
				Name: "show-extracted", Kind: KindBool, Default: "false",
				Label: "Show secret-looking extracted values",
				Help: "Reports hide extracted values whose names look secret (token, password, key, session …) and any " +
					"secret environment value. Turn this on only to debug locally; the values then appear in the report.",
				Group: GroupAdvanced,
			},
			{
				Name: "var", Kind: KindString, Repeatable: true,
				Label: "Variable overrides",
				Help: "name=value, repeatable: set or override one environment variable for this run only. " +
					"Do not put secrets here; command lines are visible to other processes. Use environment variables for secrets.",
				Example: "baseUrl=https://staging.example.com",
				Group:   GroupAdvanced, Deferred: true,
			},
			{
				Name: "fail-fast", Kind: KindBool, Default: "false",
				Label: "Stop at the first failing scenario",
				Help:  "When running several scenarios, stop after the first one that fails instead of running them all.",
				Group: GroupAdvanced,
			},
			{
				Name: "no-recursive", Kind: KindBool, Default: "false",
				Label: "Do not search sub-folders",
				Help:  "When you give a folder, only run the scenarios directly inside it, not those in its sub-folders.",
				Group: GroupAdvanced,
			},
			{
				Name: "timeout", Kind: KindInt, Default: "0",
				Label:   "Step timeout (ms)",
				Help:    "Give every step this many milliseconds before it is abandoned. 0 keeps each step's own timeout.",
				Example: "10000",
				Group:   GroupAdvanced,
			},
			{
				Name: "format", Short: "f", Kind: KindEnum, Enum: reportFormats, Default: "text",
				Label: "Report format", Help: formatHelp, Group: GroupEssential,
			},
			{
				Name: "output", Short: "o", Kind: KindOutputFile,
				Label: "Save report to", Help: outputHelp, Example: "reports/run.html",
				Group: GroupEssential,
			},
			{
				Name: "report", Kind: KindString, Repeatable: true,
				Label: "Also save as", Help: reportHelp, Example: "junit=reports/run.xml",
				Group: GroupAdvanced, Deferred: true,
			},
		},
		Outputs: []string{
			"A report of every step and assertion, on the screen (or in the file you choose). With several scenarios, one combined report with an overall summary.",
			"With a workspace: coverage recorded for the desktop Contracts page, scenario by scenario.",
		},
		ExitCodes: []ExitCode{
			{0, "Every step of every scenario passed every assertion.", "The pipeline step succeeds."},
			{1, "At least one assertion failed in at least one scenario.", "The pipeline step fails: the API no longer behaves as the scenarios expect."},
			{2, "The run could not happen: a file could not be read or parsed (so nothing ran), nothing was found in a folder, or a configuration error.", "The pipeline step fails: fix the command or the files before trusting any result."},
		},
	},
	{
		Name:    "conform",
		Section: SectionRun,
		Sends:   true,
		Goal:    "Spec Conformance: check an API against its OpenAPI spec",
		Summary: "Sends a request to every operation in an OpenAPI spec and checks each response against the schema the spec declares.",
		When:    "To prove a running API matches its spec with no test files to write.",
		Inputs: []Input{
			{
				Name: "spec", Positional: true, Required: true,
				Kind: KindFileOrURL, Role: RoleSpec, Accepts: specExts,
				Label:   "OpenAPI spec",
				Help:    "The OpenAPI 3.0/3.1 (or Swagger 2.0) document, as a file or an http(s) address.",
				Example: "openapi.yaml",
				Group:   GroupEssential,
			},
			{
				Name: "base-url", Short: "b", Kind: KindURL,
				Label:   "Server address",
				Help:    "Where the API is running. Overrides the first server listed in the spec.",
				Example: "http://localhost:8080",
				Group:   GroupEssential,
			},
			{
				Name: "env", Short: "e",
				Kind: KindFile, Role: RoleEnvironment, Accepts: specExts,
				Label:   "Environment",
				Help:    envHelp + " Use it to supply an auth token for secured operations.",
				Example: "environments/ci.yaml",
				Group:   GroupEssential,
			},
			{
				Name: "coverage", Kind: KindBool, Default: "false",
				Label: "Coverage summary",
				Help:  "Append a summary of how many operations received a response.",
				Group: GroupEssential,
			},
			{
				Name: "var", Kind: KindString, Repeatable: true,
				Label: "Variable overrides",
				Help: "name=value, repeatable: set or override one environment variable for this run only. " +
					"Do not put secrets here; command lines are visible to other processes. Use environment variables for secrets.",
				Example: "token=abc",
				Group:   GroupAdvanced, Deferred: true,
			},
			{
				Name: "negative", Kind: KindBool, Default: "false",
				Label: "Negative probes",
				Help: "Also send deliberately wrong requests (missing required fields, wrong types, no credentials, " +
					"missing parameters) and check the API rejects them with a 4xx.",
				Group: GroupAdvanced,
			},
			{
				Name: "fail-fast", Kind: KindBool, Default: "false",
				Label: "Stop at the first failure",
				Help:  "Stop after the first violation or execution error instead of checking every operation.",
				Group: GroupAdvanced,
			},
			{
				Name: "explain", Kind: KindBool, Default: "false",
				Label: "Explain failures",
				Help: "Under each failing operation, say in plain language what the spec expected, what the server sent, why that fails and what to change. " +
					"The JSON, HTML, Markdown and JUnit reports always include these explanations; the screen output only with this option, so existing logs do not change.",
				Group: GroupAdvanced,
			},
			{
				Name: "read-only", Kind: KindBool, Default: "false",
				Label: "Read requests only",
				Help: "Send only GET and HEAD requests. POST, PUT, PATCH and DELETE operations are skipped and never sent, " +
					"so the check cannot create, change or delete data. Use it against a shared or production-like server.",
				Group: GroupEssential,
			},
			{
				Name: "changed-against", Kind: KindString,
				Label: "Only what changed since",
				Help: "Check only the operations that are new or changed compared with the spec at this git ref, for pull requests: " +
					"for example origin/main. It needs git and a local spec file (and in CI a checkout with full history). " +
					"It follows the spec only, so a server fault with no spec change is not seen: keep a full run on your main branch.",
				Example: "origin/main",
				Group:   GroupAdvanced,
			},
			{
				Name: "setup", Kind: KindFile, Accepts: specExts,
				Label: "Run a scenario first",
				Help: "A scenario that runs before the check, usually a login. Whatever its steps extract (a token, an id) is available to the " +
					"generated requests as {{name}}, so secured operations are sent instead of being reported as not sent. The scenario runs against " +
					"the same environment; if it fails, the check does not start (exit code 2). Extracted values are never printed, and ones named like a credential are masked in reports.",
				Example: "scenarios/login.yaml",
				Group:   GroupAdvanced,
			},
			{
				Name: "fail-on", Kind: KindEnum, Enum: []string{"failure", "warning"}, Default: "failure",
				Label: "Fail the run on",
				Help: "failure (the default) fails the run only on findings that are failures. warning also fails it on warnings. " +
					"Warnings are always shown in the report. Notes never fail a run.",
				Group: GroupAdvanced,
			},
			{
				Name: "baseline", Kind: KindString,
				Label:   "Accept recorded violations",
				Help:    "Violations already listed in this baseline file are accepted; only new ones fail the run, and fixed ones are reported.",
				Example: "conform-baseline.yaml",
				Group:   GroupAdvanced, Deferred: true,
			},
			{
				Name: "write-baseline", Kind: KindString,
				Label:   "Record violations as a baseline",
				Help:    "Write today's violations to this file and exit 0, so a long-lived API can adopt the check and improve gradually.",
				Example: "conform-baseline.yaml",
				Group:   GroupAdvanced, Deferred: true,
			},
			{
				Name: "list", Kind: KindBool, Default: "false",
				Label: "List what is needed",
				Help: "Send nothing to the API: list every operation with the values its request needs and the ones nothing provides. " +
					"Use it before the first run to see what to put in the environment. Works with the spec, environment, overrides, base URL, filters, read-only and changed-against; " +
					"writes text or json, and exits 0 once the spec has been read.",
				Group: GroupAdvanced, Deferred: true,
			},
			{
				Name: "tags", Kind: KindString,
				Label:   "Only these tags",
				Help:    "Only check operations that carry one of these OpenAPI tags. Separate several with commas.",
				Example: "users,orders",
				Group:   GroupAdvanced,
			},
			{
				Name: "paths", Kind: KindString,
				Label:   "Only these path prefixes",
				Help:    "Only check operations whose path, as the spec writes it, starts with one of these prefixes (so /latency/ also selects /latency/{ms}). Separate several with commas. A prefix that matches nothing is an error, not a pass.",
				Example: "/users,/orders",
				Group:   GroupAdvanced,
			},
			{
				Name: "request-timeout", Kind: KindInt, Default: "10000",
				Label:   "Request timeout (ms)",
				Help:    "How long to wait for each request before giving up.",
				Example: "10000",
				Group:   GroupAdvanced,
			},
			{
				Name: "max-response-time", Kind: KindInt, Default: "0",
				Label:   "Slowest acceptable response (ms)",
				Help:    "Fail an operation whose response takes longer than this. The response is still compared with the spec. 0 means no limit. Limits are wall-clock: leave a margin.",
				Example: "500",
				Group:   GroupAdvanced,
			},
			{
				Name: "max-response-time-for", Kind: KindString, Repeatable: true,
				Label:   "Response-time limit for some operations (ms)",
				Help:    "/prefix=ms, tag:name=ms or \"GET /path=ms\", repeatable: a different limit. An operation rule wins over a path prefix, the longest prefix over tags, and the strictest tag holds; 0 turns the limit off.",
				Example: "/reports=2000",
				Group:   GroupAdvanced, Deferred: true,
			},
			{
				Name: "format", Short: "f", Kind: KindEnum, Enum: reportFormats, Default: "text",
				Label: "Report format", Help: formatHelp, Group: GroupEssential,
			},
			{
				Name: "output", Short: "o", Kind: KindOutputFile,
				Label: "Save report to", Help: outputHelp, Example: "reports/conform.html",
				Group: GroupEssential,
			},
			{
				Name: "report", Kind: KindString, Repeatable: true,
				Label: "Also save as", Help: reportHelp, Example: "junit=reports/conform.xml",
				Group: GroupAdvanced, Deferred: true,
			},
		},
		Outputs: []string{
			"A pass/fail line per operation with the violations found, on the screen (or in the file you choose).",
			"The run is also recorded in your local history so coverage can build up across runs.",
			"With negative probes: a second section showing which invalid requests the API wrongly accepted.",
		},
		ExitCodes: []ExitCode{
			{0, "Every operation conformed to the spec.", "The pipeline step succeeds."},
			{1, "At least one response broke the spec, a request failed, or a negative probe was accepted.", "The pipeline step fails: the API and its spec disagree."},
			{2, "The spec could not be read or parsed, or a configuration error.", "The pipeline step fails: fix the command or the spec first."},
		},
	},
	{
		Name:          "validate",
		Section:       SectionRun,
		FindsProblems: true,
		NeedsOneOf:    []string{"scenario-file", "spec"},
		Goal:          "Check scenario files for mistakes, without sending anything",
		Summary:       "Reads scenario files and reports mistakes. Nothing is sent. With Strict it also reports scenarios that are valid but weak; with a spec it checks the OpenAPI document itself.",
		When:          "Before committing a scenario or a spec, or as a fast first step in a pipeline, before anything talks to an API.",
		Inputs: []Input{
			{
				Name: "scenario-file", Positional: true,
				Kind: KindPath, Role: RoleScenario, Accepts: specExts,
				Label:   "Scenario or folder",
				Help:    "A scenario file, or a folder to check every scenario inside it. Optional when you give a spec to check.",
				Example: "scenarios/",
				Group:   GroupEssential,
			},
			{
				Name: "spec", Kind: KindFile, Role: RoleSpec, Accepts: specExts,
				Label:   "OpenAPI spec to check",
				Help:    "Also check the spec itself: a missing operationId, a required property that is not declared, an example or default that does not fit its schema, paths that differ only in a parameter name.",
				Example: "openapi.yaml",
				Group:   GroupEssential,
			},
			{
				Name: "strict", Kind: KindBool, Default: "false",
				Label: "Strict check",
				Help:  "Also warn about steps that check nothing and extract nothing, and extractions no later step uses. Warnings then fail the check.",
				Group: GroupEssential,
			},
			{
				Name: "env", Short: "e", Kind: KindFile, Role: RoleEnvironment, Accepts: specExts,
				Label:    "Environment",
				Help:     "With Strict: the environment the scenarios will run against, so a {{name}} that nothing defines can be found.",
				Example:  "environments/local.yaml",
				Requires: []Requirement{{Input: "strict"}},
				Group:    GroupEssential,
			},
			{
				Name: "no-recursive", Kind: KindBool, Default: "false",
				Label: "Top level of folders only",
				Help:  "For folders: do not look in sub-folders.",
				Group: GroupAdvanced,
			},
			{
				Name: "format", Short: "f", Kind: KindEnum, Enum: []string{"text", "json"}, Default: "text",
				Label: "Report format", Help: "text for people, json for scripts.", Group: GroupEssential,
			},
			{
				Name: "output", Short: "o", Kind: KindOutputFile,
				Label: "Save result to", Help: outputHelp, Example: "reports/validate.json",
				Group: GroupEssential,
			},
		},
		Outputs: []string{
			"OK, or one line per mistake (with the step), on the screen or in the file you choose. It does not mean the scenario will pass: nothing was sent.",
		},
		ExitCodes: []ExitCode{
			{0, "No errors (and, with Strict, no warnings).", "The pipeline step succeeds."},
			{1, "A file has errors or warnings, or is not valid YAML or JSON.", "The pipeline step fails: fix the files the report names."},
			{2, "A file could not be read (for example, it does not exist), or the command was wrong.", "The pipeline step fails: fix the command or the path first."},
		},
	},
	{
		Name:    "diff",
		Section: SectionChanges,
		Goal:    "Detect breaking changes between two specs",
		Summary: "Compares two versions of an OpenAPI spec and classifies every change as breaking, potentially breaking, or informational.",
		When:    "Before shipping a new API version, to see what would break existing clients.",
		Inputs: []Input{
			{
				Name: "base-spec", Positional: true, Required: true,
				Kind: KindFileOrURL, Role: RoleSpec, Accepts: specExts,
				Label:   "Current spec",
				Help:    "The spec clients use today (the baseline).",
				Example: "openapi-v1.yaml",
				Group:   GroupEssential,
			},
			{
				Name: "revision-spec", Positional: true, Required: true,
				Kind: KindFileOrURL, Role: RoleSpec, Accepts: specExts,
				Label:   "New spec",
				Help:    "The spec you are about to ship. It is compared against the current one.",
				Example: "openapi-v2.yaml",
				Group:   GroupEssential,
			},
			{
				Name: "breaking-only", Kind: KindBool, Default: "false",
				Label: "Only breaking changes",
				Help:  "Hide informational and potentially-breaking changes.",
				Group: GroupEssential,
			},
			{
				Name: "fail-on", Kind: KindEnum, Enum: []string{"breaking", "warning", "info"}, Default: "breaking",
				Label: "Fail when a change is at least",
				Help: "How serious a change must be before the command fails. breaking (the default) fails only on " +
					"breaking changes; warning also fails on potentially breaking ones; info fails on any change. " +
					"It cannot be combined with Only breaking changes.",
				Group: GroupEssential,
			},
			{
				Name: "against", Kind: KindString,
				Label: "Compare against a git ref",
				Help: "Give one spec file and compare it with its version at this git ref (for example origin/main), " +
					"read through git. Needs git and a repository.",
				Example: "origin/main",
				Group:   GroupAdvanced, Deferred: true,
			},
			{
				Name: "format", Short: "f", Kind: KindEnum, Enum: reportFormats, Default: "text",
				Label: "Report format", Help: formatHelp, Group: GroupEssential,
			},
			{
				Name: "output", Short: "o", Kind: KindOutputFile,
				Label: "Save report to", Help: outputHelp, Example: "reports/diff.html",
				Group: GroupEssential,
			},
			{
				Name: "report", Kind: KindString, Repeatable: true,
				Label: "Also save as", Help: reportHelp, Example: "junit=reports/diff.xml",
				Group: GroupAdvanced, Deferred: true,
			},
		},
		Outputs: []string{
			"A list of changes, each marked ERR (breaking), WARN or INFO, on the screen (or in the file you choose).",
		},
		ExitCodes: []ExitCode{
			{0, "No change at or above the --fail-on level (breaking by default).", "The pipeline step succeeds: safe to ship."},
			{1, "One or more changes at or above the --fail-on level (breaking by default).", "The pipeline step fails: review before shipping."},
			{2, "A spec could not be read or parsed, or a configuration error.", "The pipeline step fails: fix the command or the specs first."},
		},
	},
	{
		Name:    "impact",
		Section: SectionChanges,
		Goal:    "Find which scenarios a spec change breaks",
		Summary: "Compares two versions of a spec as diff does, then looks through your scenario files for steps that call something the change breaks. Nothing is sent.",
		When:    "Before shipping a new API version, to see which of your own scenarios must change with it.",
		Inputs: []Input{
			{
				Name: "base-spec", Positional: true, Required: true,
				Kind: KindFileOrURL, Role: RoleSpec, Accepts: specExts,
				Label: "Current spec", Help: "The spec clients use today (the baseline).",
				Example: "openapi-v1.yaml", Group: GroupEssential,
			},
			{
				Name: "revision-spec", Positional: true, Required: true,
				Kind: KindFileOrURL, Role: RoleSpec, Accepts: specExts,
				Label: "New spec", Help: "The spec you are about to ship.",
				Example: "openapi-v2.yaml", Group: GroupEssential,
			},
			{
				Name: "scenario-file", Positional: true, Required: true,
				Kind: KindPath, Role: RoleScenario, Accepts: specExts,
				Label:   "Scenario or folder",
				Help:    "The scenarios to look through. It knows only the files you give it: no result for the others.",
				Example: "scenarios/", Group: GroupEssential,
			},
			{
				Name: "no-recursive", Kind: KindBool, Default: "false",
				Label: "Top level of folders only", Help: "For folders: do not look in sub-folders.",
				Group: GroupAdvanced,
			},
			{
				Name: "format", Short: "f", Kind: KindEnum, Enum: []string{"text", "json"}, Default: "text",
				Label: "Report format", Help: "text for people, json for scripts.", Group: GroupEssential,
			},
			{
				Name: "output", Short: "o", Kind: KindOutputFile,
				Label: "Save report to", Help: outputHelp, Example: "reports/impact.json",
				Group: GroupEssential,
			},
		},
		Outputs: []string{
			"The breaking changes, then the scenarios with a step that calls one of them (file, step and reason), or a line saying none match.",
		},
		ExitCodes: []ExitCode{
			{0, "No scenario you gave is affected.", "The pipeline step succeeds. This speaks only for these files, not for all your clients."},
			{1, "At least one step calls something the change breaks.", "The pipeline step fails: update the scenario together with the spec."},
			{2, "A spec or a file could not be read.", "The pipeline step fails: fix the command or the files first."},
		},
	},
	{
		Name:    "coverage list",
		Section: SectionCoverage,
		Goal:    "See how much of each spec your tests have reached",
		Summary: "One summary per spec in a workspace: how many operations were covered, how many not, and how they went. Nothing is sent.",
		When:    "To see where coverage stands across your specs before looking at the gaps of one.",
		Inputs: []Input{
			{
				Name: "workspace", Short: "w", Required: true,
				Kind: KindDir, Role: RoleWorkspace,
				Label: "Workspace folder", Help: "The folder where runs recorded their coverage.",
				Example: ".", Group: GroupEssential,
			},
			{
				Name: "format", Short: "f", Kind: KindEnum, Enum: []string{"text", "json", "csv", "markdown", "html"}, Default: "text",
				Label: "Report format", Help: "text, json, csv, markdown or html.", Group: GroupEssential,
			},
			{
				Name: "output", Short: "o", Kind: KindOutputFile,
				Label: "Save report to", Help: outputHelp, Example: "reports/coverage-list.html",
				Group: GroupEssential,
			},
		},
		Outputs: []string{"One line per spec: Covered, Not covered, Passing and Failing, with the number of operations."},
		ExitCodes: []ExitCode{
			{0, "The report was made.", "The pipeline step succeeds."},
			{2, "The command was wrong, or the workspace is not a folder.", "The pipeline step fails: fix the command first."},
		},
	},
	{
		Name:    "coverage quality",
		Section: SectionCoverage,
		Goal:    "Show what your tests have not proven about a spec",
		Summary: "Reads the coverage recorded in a workspace over many runs and lists the gaps: operations never reached, only the happy path, secured operations never tried with credentials, and declared errors that never happened. Nothing is sent.",
		When:    "After runs recorded with a spec and a workspace, to see what is untested, or as a gate that fails when there is a gap.",
		Inputs: []Input{
			{
				Name: "spec-file", Positional: true, Required: true,
				Kind: KindFileOrURL, Role: RoleSpec, Accepts: specExts,
				Label: "Spec", Help: "The spec the runs were recorded against.",
				Example: "openapi.yaml", Group: GroupEssential,
			},
			{
				Name: "workspace", Short: "w", Required: true,
				Kind: KindDir, Role: RoleWorkspace,
				Label:   "Workspace folder",
				Help:    "The folder where runs recorded their coverage (the one you gave run with its workspace option).",
				Example: ".",
				Group:   GroupEssential,
			},
			{
				Name: "fail-on-gaps", Kind: KindBool, Default: "false",
				Label: "Fail when there is a gap",
				Help:  "Exit 1 when a gap exists, or when nothing was recorded for the spec. Without it, gaps are only reported.",
				Group: GroupEssential,
			},
			{
				Name: "format", Short: "f", Kind: KindEnum, Enum: []string{"text", "json", "csv", "markdown", "html"}, Default: "text",
				Label: "Report format",
				Help:  "text, json, csv, markdown or html. With no data recorded, text prints a sentence; the others give a report with nothing covered.",
				Group: GroupEssential,
			},
			{
				Name: "output", Short: "o", Kind: KindOutputFile,
				Label: "Save report to", Help: outputHelp, Example: "reports/coverage.html",
				Group: GroupEssential,
			},
		},
		Outputs: []string{
			"Per operation: NEVER EXERCISED, HAPPY PATH ONLY, SECURED NEVER AUTHED and UNTESTED ERROR PATHS, with a total.",
		},
		ExitCodes: []ExitCode{
			{0, "The report was made (with Fail when there is a gap: there was data and no gap).", "The pipeline step succeeds."},
			{1, "With Fail when there is a gap: a gap, or nothing was recorded.", "The pipeline step fails: add the missing tests, or record runs first."},
			{2, "The spec or the command was wrong, or the workspace is not a folder.", "The pipeline step fails: fix the command first."},
		},
	},
	{
		Name:    "coverage reset",
		Section: SectionCoverage,
		Goal:    "Forget the coverage recorded for one spec",
		Summary: "Deletes what runs recorded for one spec in a workspace, so the next runs start from nothing.",
		When:    "After a big change to the API, when old results would mislead.",
		Warning: "This deletes the coverage recorded for this spec in the workspace. There is no undo. The builder only writes the command; nothing is deleted until you run it.",
		Inputs: []Input{
			{
				Name: "spec-file", Positional: true, Required: true,
				Kind: KindFileOrURL, Role: RoleSpec, Accepts: specExts,
				Label:   "Spec",
				Help:    "Written as it was in the runs: a file by its path, a web address by its exact text.",
				Example: "openapi.yaml", Group: GroupEssential,
			},
			{
				Name: "workspace", Short: "w", Required: true,
				Kind: KindDir, Role: RoleWorkspace,
				Label: "Workspace folder", Help: "The folder where runs recorded their coverage.",
				Example: ".", Group: GroupEssential,
			},
		},
		Outputs: []string{"A line saying the coverage was reset, or that nothing was stored for the spec."},
		ExitCodes: []ExitCode{
			{0, "The coverage was reset, or there was nothing to reset.", "The pipeline step succeeds."},
			{2, "The spec or the command was wrong, or the workspace is not a folder.", "The pipeline step fails: fix the command first."},
		},
	},
	{
		Name:    "bundle validate",
		Section: SectionFiles,
		Goal:    "Check a bundle file for errors",
		Summary: "Reads a bundle (environments, requests and scenarios in one file) and reports errors. Nothing is sent.",
		When:    "Before running or importing a bundle you did not write, or one an AI assistant made.",
		Inputs: []Input{
			{
				Name: "bundle-file", Positional: true, Required: true,
				Kind: KindFile, Role: RoleBundle, Accepts: specExts,
				Label: "Bundle file", Help: "The bundle to check.", Example: "bundle.yaml", Group: GroupEssential,
			},
			{
				Name: "spec", Short: "s", Kind: KindFileOrURL, Role: RoleSpec, Accepts: specExts,
				Label: "OpenAPI spec", Help: "The spec you would give to run or import, so scenario checks against it are included.",
				Example: "openapi.yaml", Group: GroupEssential,
			},
		},
		Outputs: []string{"Bundle is valid, or one line per error. Warnings are printed and do not fail."},
		ExitCodes: []ExitCode{
			{0, "The bundle is valid (warnings are printed and do not fail).", "The pipeline step succeeds."},
			{1, "The bundle has errors.", "The pipeline step fails: fix the bundle."},
			{2, "The file could not be read or parsed.", "The pipeline step fails: fix the command or the file first."},
		},
	},
	{
		Name:    "bundle run",
		Section: SectionFiles,
		Sends:   true,
		Goal:    "Run the scenarios inside a bundle",
		Summary: "Validates a bundle, then runs its scenarios step by step as run does. Any error stops the run before anything is sent.",
		When:    "To run what someone shared, or what an AI assistant wrote, without saving it first.",
		Warning: "A bundle you did not write is like a script you did not write: it sends whatever it says, to whatever address it names, including DELETE. Read it first.",
		Inputs: []Input{
			{
				Name: "bundle-file", Positional: true, Required: true,
				Kind: KindFile, Role: RoleBundle, Accepts: specExts,
				Label: "Bundle file", Help: "The bundle to run.", Example: "bundle.yaml", Group: GroupEssential,
			},
			{
				Name: "env", Short: "e", Kind: KindString,
				Label:   "Bundle environment name",
				Help:    "The name of one of the bundle's own environments. Needed when it has more than one.",
				Example: "ci", Group: GroupEssential,
			},
			{
				Name: "spec", Short: "s", Kind: KindFileOrURL, Role: RoleSpec, Accepts: specExts,
				Label: "OpenAPI spec", Help: "Replaces the spec of every scenario.", Example: "openapi.yaml", Group: GroupEssential,
			},
			{
				Name: "format", Short: "f", Kind: KindEnum, Enum: []string{"text", "json", "junit", "html", "markdown", "github"}, Default: "text",
				Label: "Report format", Help: formatHelp + " github writes workflow commands that annotate a pull request.", Group: GroupEssential,
			},
			{
				Name: "output", Short: "o", Kind: KindOutputFile,
				Label: "Save report to", Help: outputHelp, Example: "reports/bundle.html", Group: GroupEssential,
			},
			{
				Name: "env-file", Kind: KindFile, Role: RoleEnvironment, Accepts: specExts,
				Label: "Environment file", Help: "Use this environment file instead of the bundle's own.",
				Example: "environments/ci.yaml", Group: GroupAdvanced,
			},
			{
				Name: "workspace", Short: "w", Kind: KindDir, Role: RoleWorkspace,
				Label: "Accumulate coverage in workspace", Help: "Add what each scenario reached to this workspace's coverage. Needs a spec.",
				Example: ".", Group: GroupAdvanced,
			},
			{
				Name: "seed", Kind: KindInt, Default: "0",
				Label: "Random seed", Help: "Seed for random and dynamic values. Without it a random one is used and printed in the report.",
				Group: GroupAdvanced,
			},
			{
				Name: "show-extracted", Kind: KindBool, Default: "false",
				Label: "Show extracted values", Help: "Also show extracted values whose names look secret. Secret environment values stay hidden.",
				Group: GroupAdvanced,
			},
			{
				Name: "scenario", Kind: KindString, Repeatable: true,
				Label: "Only this scenario", Help: "Run only the scenario with this title or file name. Repeatable.",
				Group: GroupAdvanced, Deferred: true,
			},
			{
				Name: "var", Kind: KindString, Repeatable: true,
				Label: "Set a variable", Help: "name=value for this run. Repeatable. Stays in your shell history.",
				Group: GroupAdvanced, Deferred: true,
			},
			{
				Name: "report", Kind: KindString, Repeatable: true,
				Label: "Also save as", Help: reportHelp, Example: "junit=reports/bundle.xml",
				Group: GroupAdvanced, Deferred: true,
			},
		},
		Outputs: []string{"A result per scenario and step, like run, on the screen or in the file you choose."},
		ExitCodes: []ExitCode{
			{0, "No scenario failed.", "The pipeline step succeeds. A bundle in which nothing was checked also exits 0: gate on the outcome in the JSON report."},
			{1, "At least one scenario failed.", "The pipeline step fails: read the report."},
			{2, "The bundle is invalid or unreadable, a named scenario matched nothing, or a spec could not be loaded. Nothing was sent.", "The pipeline step fails: fix the command or the bundle first."},
		},
	},
	{
		Name:    "bundle import",
		Section: SectionFiles,
		Goal:    "Save a bundle's files into a workspace",
		Summary: "Writes the bundle's environments, requests and scenarios as ordinary files under the workspace. If the bundle has any error, nothing is written.",
		When:    "To take a shared bundle into your own workspace.",
		Inputs: []Input{
			{
				Name: "bundle-file", Positional: true, Required: true,
				Kind: KindFile, Role: RoleBundle, Accepts: specExts,
				Label: "Bundle file", Help: "The bundle to import.", Example: "bundle.yaml", Group: GroupEssential,
			},
			{
				Name: "workspace", Short: "w", Required: true, Kind: KindDir, Role: RoleWorkspace,
				Label: "Workspace folder", Help: "The workspace folder to write into.", Example: ".", Group: GroupEssential,
			},
			{
				Name: "dry-run", Kind: KindBool, Default: "false",
				Label: "Only show what would be written", Help: "Shows what would be written without writing it. A good first step.",
				Group: GroupEssential,
			},
			{
				Name: "on-conflict", Kind: KindEnum, Enum: []string{"rename", "skip", "overwrite"}, Default: "rename",
				Label:   "When a file already exists",
				Help:    "rename writes a new file next to it, skip leaves the old one, overwrite replaces it without keeping a copy.",
				Warns:   "overwrite replaces existing files without keeping a copy. Run with the dry run option first.",
				WarnsOn: "overwrite",
				Group:   GroupEssential,
			},
			{
				Name: "spec-file", Short: "s", Kind: KindFileOrURL, Role: RoleSpec, Accepts: specExts,
				Label: "OpenAPI spec", Help: "Replaces the spec of every imported scenario.", Example: "openapi.yaml", Group: GroupAdvanced,
			},
		},
		Outputs: []string{"What was written, renamed or skipped, in requests/, scenarios/ and environments/ of the workspace."},
		ExitCodes: []ExitCode{
			{0, "The files were written (or, with the dry run option, listed).", "The pipeline step succeeds."},
			{2, "The bundle is invalid or could not be read. Nothing was written.", "The pipeline step fails: fix the bundle or the command first."},
		},
	},
	{
		Name:    "bundle export",
		Section: SectionFiles,
		Goal:    "Write a workspace as one bundle file",
		Summary: "Collects the workspace's environments, requests and scenarios into one file you can share. The workspace is not changed.",
		When:    "To share a set of tests, or to keep a copy of a workspace.",
		Inputs: []Input{
			{
				Name: "workspace", Short: "w", Required: true, Kind: KindDir, Role: RoleWorkspace,
				Label: "Workspace folder", Help: "The workspace folder to export.", Example: ".", Group: GroupEssential,
			},
			{
				Name: "output", Short: "o", Kind: KindOutputFile,
				Label: "Save bundle to", Help: "The file to write. Without it the bundle is printed to the screen.",
				Example: "bundle.yaml", Group: GroupEssential,
			},
			{
				Name: "keep-secrets", Kind: KindBool, Default: "false",
				Label: "Keep secret values", Help: "Write secret values as they are, instead of CHANGE_ME.",
				Warns: "The bundle will contain your secret values. Do not share it.",
				Group: GroupEssential,
			},
		},
		Outputs: []string{"The bundle, in the file you choose or on the screen. Secret values are CHANGE_ME unless you keep them."},
		ExitCodes: []ExitCode{
			{0, "The bundle was written.", "The pipeline step succeeds."},
			{2, "The workspace could not be read, or the command was wrong.", "The pipeline step fails: fix the command first."},
		},
	},
	{
		Name:    "generate",
		Section: SectionFiles,
		Goal:    "Make one request file per operation of a spec",
		Summary: "Reads an OpenAPI spec and writes one request file for each operation, with the method, address, required headers and parameters.",
		When:    "To start a collection of requests from a spec instead of typing each one.",
		Warning: "Files with a generated name that already hold other content are not replaced (nothing is written and it exits 2), unless you choose the replace option.",
		Inputs: []Input{
			{
				Name: "spec-file", Positional: true, Required: true,
				Kind: KindFileOrURL, Role: RoleSpec, Accepts: specExts,
				Label: "Spec", Help: "The OpenAPI document to read.", Example: "openapi.yaml", Group: GroupEssential,
			},
			{
				Name: "output", Short: "o", Kind: KindOutputDir,
				Label: "Folder for the files", Help: "Where to write them. Without it, a folder named after the spec's title is made where you run the command.",
				Example: "requests", Group: GroupEssential,
			},
			{
				Name: "dry-run", Kind: KindBool, Default: "false",
				Label: "Only show what would be generated", Help: "Prints what would be generated without writing any file.",
				Group: GroupEssential,
			},
			{
				Name: "force", Kind: KindBool, Default: "false",
				Label: "Replace files that exist", Help: "Replace files that exist with other content. Without it, such a file stops the command.",
				Warns: "This replaces generated files you may have edited. Generate into a new folder, or run with the dry run option first.",
				Group: GroupEssential,
			},
			{
				Name: "base-url", Short: "b", Kind: KindURL,
				Label: "Server address", Help: "Use this address instead of the one in the spec.",
				Example: "https://api.example.com/v1", Group: GroupAdvanced,
			},
			{
				Name: "format", Short: "f", Kind: KindEnum, Enum: []string{"text", "json"}, Default: "text",
				Label: "Report format", Help: "text for people, json for scripts.", Group: GroupAdvanced,
			},
		},
		Outputs: []string{"The list of files written, or already as they would be."},
		ExitCodes: []ExitCode{
			{0, "The files were written (or were already as they would be).", "The pipeline step succeeds."},
			{2, "The spec could not be read or is not valid, or a file is in the way.", "The pipeline step fails: fix the spec, or choose another folder or the replace option."},
		},
	},
	{
		Name:    "request",
		Section: SectionFiles,
		Sends:   true,
		Goal:    "Send one saved request",
		Summary: "Sends the request in one request file and shows the answer, with a note on what to check when it looks wrong.",
		When:    "To try one request from a terminal, or as a single step in a script.",
		Warning: "This sends the request for real, to the address the file names, with the method it names, including DELETE.",
		Inputs: []Input{
			{
				Name: "request-file", Positional: true, Required: true,
				Kind: KindFile, Role: RoleRequest, Accepts: specExts,
				Label: "Request file", Help: "The saved request to send.", Example: "requests/ping.yaml", Group: GroupEssential,
			},
			{
				Name: "env", Short: "e", Kind: KindFile, Role: RoleEnvironment, Accepts: specExts,
				Label: "Environment", Help: envHelp, Example: "environments/local.yaml", Group: GroupEssential,
			},
			{
				Name: "format", Short: "f", Kind: KindEnum, Enum: []string{"text", "json"}, Default: "text",
				Label: "Report format", Help: "text for people, json for scripts.", Group: GroupEssential,
			},
			{
				Name: "timeout", Kind: KindInt, Default: "0",
				Label: "Timeout (ms)", Help: "Overrides the timeout in the file. 0 uses the file's value.",
				Group: GroupAdvanced,
			},
		},
		Outputs: []string{"The status, headers, timing and body of the answer."},
		ExitCodes: []ExitCode{
			{0, "The server answered, with any status.", "The pipeline step succeeds, even for a 404 or 500: check the status yourself if it matters."},
			{1, "Not sent (a {{name}} has no value), or no answer: it could not connect, timed out, or the address is not usable.", "The pipeline step fails."},
			{2, "The file could not be read, or is not a request file.", "The pipeline step fails: fix the command or the file first."},
		},
	},
	{
		Name:    "init",
		Section: SectionFiles,
		Goal:    "Set up a project so commands need few or no flags",
		Summary: "Creates a project file (clrsig.yaml), a local and a CI environment file, and empty scenarios, requests and specs folders. It only creates what is missing and never overwrites or deletes.",
		When:    "At the start of a project, or to see what a project would need, with the dry run option.",
		Inputs: []Input{
			{
				Name: "folder", Positional: true, Kind: KindOutputDir,
				Label: "Project folder", Help: "Where to set up the project. Without it, the folder you run the command from.",
				Example: ".", Group: GroupEssential,
			},
			{
				Name: "spec", Kind: KindFileOrURL, Role: RoleSpec, Accepts: specExts,
				Label:   "OpenAPI spec",
				Help:    "Written into the project file. A file is checked to parse, and the values its requests need are listed in the environment files. A web address is not fetched, except with Start from the spec.",
				Example: "openapi.yaml", Group: GroupEssential,
			},
			{
				Name: "smoke", Kind: KindBool, Default: "false",
				Label:    "Start from the spec, with smoke scenarios",
				Help:     "Also copies the spec into specs/, makes one request file per operation and read-only smoke scenarios (GET and HEAD only). The server is the one given here, or else the spec's first. A spec web address is fetched.",
				Requires: []Requirement{{Input: "spec"}},
				Group:    GroupEssential,
			},
			{
				Name: "base-url", Kind: KindURL,
				Label: "Server to check", Help: "Written into the project file and the local environment.",
				Example: "http://localhost:8080", Group: GroupEssential,
			},
			{
				Name: "dry-run", Kind: KindBool, Default: "false",
				Label: "Only show what would be created", Help: "Prints what would be created and writes nothing.",
				Group: GroupEssential,
			},
		},
		Outputs: []string{"A list of what was created and what was kept because it already existed."},
		ExitCodes: []ExitCode{
			{0, "It did what it said.", "The pipeline step succeeds."},
			{2, "It could not: for example a spec file that does not parse.", "The pipeline step fails: fix the command or the spec first."},
		},
	},
	{
		Name:    "init github-actions",
		Section: SectionFiles,
		Goal:    "Get a GitHub Actions workflow that runs the check",
		Summary: "Prints a ready workflow that runs conform on pull requests, using the spec and environment from the project file when there is one, and keeps the reports as an artifact.",
		When:    "When you want the check to run on every pull request.",
		Inputs: []Input{
			{
				Name: "write", Kind: KindBool, Default: "false",
				Label: "Save the workflow", Help: "Save it to .github/workflows/clrsig.yml instead of printing it. A file that exists is not replaced. Run it from the repository root.",
				Group: GroupEssential,
			},
			{
				Name: "output", Kind: KindOutputFile,
				Label: "Save to another file", Help: "With Save the workflow: the file to create instead of .github/workflows/clrsig.yml.",
				Example:  ".github/workflows/api-check.yml",
				Requires: []Requirement{{Input: "write"}},
				Group:    GroupAdvanced,
			},
		},
		Outputs: []string{"The workflow on the screen, or a line saying where it was saved."},
		ExitCodes: []ExitCode{
			{0, "It did what it said.", "The pipeline step succeeds."},
			{2, "It could not: for example, the file to save already exists.", "The pipeline step fails: choose another file or remove the old one."},
		},
	},
	{
		Name:    "config show",
		Section: SectionFiles,
		Goal:    "See what a command takes from the project file",
		Summary: "For conform, run and validate, lists each setting the project file can supply, its value, and whether it comes from the file or is the built-in default. This is what the command uses when you give no flag and no argument.",
		When:    "To find out why a command behaves as it does, or what it will do when you leave a value out.",
		Inputs: []Input{
			{
				Name: "command", Positional: true, Kind: KindEnum, Enum: []string{"conform", "run", "validate"},
				Label: "Command", Help: "Show only this command's settings. Without it, all three.",
				Example: "conform", Group: GroupEssential,
			},
		},
		Outputs: []string{"One line per setting: its value and where it comes from."},
		ExitCodes: []ExitCode{
			{0, "The settings were shown.", "The pipeline step succeeds."},
			{2, "A command it does not cover, or a project file that cannot be read.", "The pipeline step fails: fix the command or the project file."},
		},
	},
	{
		Name:    "import",
		Section: SectionFiles,
		Goal:    "Bring in requests from Postman or Insomnia",
		Summary: "Reads a Postman Collection (v2.1) or an Insomnia export (v4) and writes one request file per request, in the same layout the desktop app's import uses. Nothing existing is overwritten.",
		When:    "To move a collection you already have into a workspace.",
		Inputs: []Input{
			{
				Name: "kind", Positional: true, Required: true, Kind: KindEnum, Enum: []string{"postman", "insomnia"},
				Label: "Exported from", Help: "Which tool made the file.", Example: "postman", Group: GroupEssential,
			},
			{
				Name: "file", Positional: true, Required: true, Kind: KindFile, Accepts: []string{".json"},
				Label: "Export file", Help: "The collection or export to read.", Example: "collection.json", Group: GroupEssential,
			},
			{
				Name: "output", Short: "o", Kind: KindOutputDir, Default: "requests",
				Label: "Folder for the request files", Help: "Where to write them. A name already taken gets a -2, -3 suffix.",
				Example: "requests", Group: GroupEssential,
			},
			{
				Name: "dry-run", Kind: KindBool, Default: "false",
				Label: "Only show the files", Help: "Shows the files that would be written without writing them.",
				Group: GroupEssential,
			},
			{
				Name: "format", Short: "f", Kind: KindEnum, Enum: []string{"text", "json"}, Default: "text",
				Label: "Report format", Help: "text for people, json for scripts.", Group: GroupAdvanced,
			},
		},
		Outputs: []string{"The files written, or listed with the dry run option."},
		ExitCodes: []ExitCode{
			{0, "The requests were converted (or listed, with the dry run option).", "The pipeline step succeeds."},
			{1, "Some requests could not be written.", "The pipeline step fails: read the list of what failed."},
			{2, "The file could not be read or is not a supported export.", "The pipeline step fails: fix the command or the file."},
		},
	},
}

// Note describes a command the builder explains without a form.
type Note struct {
	Name    string   // the command as typed after clrsig
	Goal    string   // one line, plain words
	Why     string   // why there is no form for it
	Example []string // the command lines worth copying
}

// Notes returns the commands that have no form.
func Notes() []Note {
	return []Note{
		{
			Name:    "mcp",
			Goal:    "Let an AI assistant use clrsig",
			Why:     "It starts a server that an AI client (Claude Desktop, Cursor) connects to. What it needs is a setting in that client, not a command line to build. It is read-only (GET and HEAD) unless started with --allow-writes.",
			Example: []string{"clrsig mcp"},
		},
		{
			Name:    "telemetry",
			Goal:    "Opt in or out of usage telemetry",
			Why:     "It changes a setting on this computer, so there is nothing to build or check. Telemetry is off until you opt in.",
			Example: []string{"clrsig telemetry status", "clrsig telemetry enable", "clrsig telemetry disable"},
		},
	}
}

// All returns the catalogued commands.
func All() []Command {
	out := make([]Command, len(catalog))
	copy(out, catalog)
	return out
}

// Get returns the named command.
func Get(name string) (Command, bool) {
	for _, c := range catalog {
		if c.Name == name {
			return c, true
		}
	}
	return Command{}, false
}
