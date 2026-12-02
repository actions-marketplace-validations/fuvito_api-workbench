package clibuild_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/clibuild"
)

func argvOf(r clibuild.Result) string { return strings.Join(r.Argv, " ") }

func TestBuild_ValidateScenarioStrictWithEnvironment(t *testing.T) {
	root := repo(t)
	r := clibuild.Build(clibuild.Request{Command: "validate", Values: map[string]string{
		"scenario-file": "scenarios/s.yaml", "strict": "true", "env": "environments/ci.yaml", "format": "json",
	}}, root)
	if !r.Valid {
		t.Fatalf("want valid, errors: %v", errorsOf(r))
	}
	want := "clrsig validate scenarios/s.yaml --strict --env environments/ci.yaml --format json"
	if got := argvOf(r); got != want {
		t.Errorf("argv\n got %s\nwant %s", got, want)
	}
}

func TestBuild_ValidateEnvironmentNeedsStrict(t *testing.T) {
	root := repo(t)
	r := clibuild.Build(clibuild.Request{Command: "validate", Values: map[string]string{
		"scenario-file": "scenarios/s.yaml", "env": "environments/ci.yaml",
	}}, root)
	if r.Valid || !strings.Contains(strings.Join(errorsOf(r), "|"), "--env needs strict check") {
		t.Errorf("want an error that --env needs Strict, got valid=%v %v", r.Valid, errorsOf(r))
	}
}

func TestBuild_ValidateNeedsAScenarioOrASpec(t *testing.T) {
	root := repo(t)
	r := clibuild.Build(clibuild.Request{Command: "validate", Values: map[string]string{"strict": "true"}}, root)
	if r.Valid || !strings.Contains(strings.Join(errorsOf(r), "|"), "give at least one of: scenario or folder or openapi spec to check") {
		t.Errorf("want a one-of error, got valid=%v %v", r.Valid, errorsOf(r))
	}

	r = clibuild.Build(clibuild.Request{Command: "validate", Values: map[string]string{"spec": "openapi.yaml"}}, root)
	if !r.Valid {
		t.Fatalf("a spec alone is enough, errors: %v", errorsOf(r))
	}
	if got := argvOf(r); got != "clrsig validate --spec openapi.yaml" {
		t.Errorf("argv %s", got)
	}
}

// Finding mistakes in the files is what validate is for: the command is still the right one to
// run, so a mistake is a finding, not a reason to refuse to build it.
func TestBuild_ValidateReportsMistakesAsFindingsNotErrors(t *testing.T) {
	root := repo(t)
	if err := os.WriteFile(filepath.Join(root, "scenarios", "bad.yaml"), []byte("schemaVersion: \"1\"\ntitle: Bad\nsteps: []\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := clibuild.Build(clibuild.Request{Command: "validate", Values: map[string]string{"scenario-file": "scenarios/bad.yaml"}}, root)
	if !r.Valid {
		t.Errorf("a broken scenario must not block building validate: %v", errorsOf(r))
	}
	if !has(r, clibuild.Warning, "no steps") {
		t.Errorf("want the mistake as a warning, got %+v", r.Messages)
	}

	// A file that is not there is a wrong input, not a finding.
	r = clibuild.Build(clibuild.Request{Command: "validate", Values: map[string]string{"scenario-file": "scenarios/nope.yaml"}}, root)
	if r.Valid {
		t.Errorf("a missing file must still be an error")
	}
}

// validate sends nothing, so a {{name}} no environment defines is not its concern.
func TestBuild_ValidateDoesNotWarnAboutVariables(t *testing.T) {
	root := repo(t)
	r := clibuild.Build(clibuild.Request{Command: "validate", Values: map[string]string{"scenario-file": "scenarios/s.yaml"}}, root)
	if has(r, clibuild.Warning, "no environment is selected") {
		t.Errorf("validate must not warn about unresolved variables: %+v", r.Messages)
	}
}

func TestBuild_ImpactNeedsTwoSpecsAndScenarios(t *testing.T) {
	root := repo(t)
	r := clibuild.Build(clibuild.Request{Command: "impact", Values: map[string]string{
		"base-spec": "openapi.yaml", "revision-spec": "api v2/openapi copy.yaml", "scenario-file": "scenarios", "format": "json",
	}}, root)
	if !r.Valid {
		t.Fatalf("want valid, errors: %v", errorsOf(r))
	}
	want := "clrsig impact openapi.yaml api v2/openapi copy.yaml scenarios --format json"
	if got := argvOf(r); got != want {
		t.Errorf("argv\n got %s\nwant %s", got, want)
	}

	r = clibuild.Build(clibuild.Request{Command: "impact", Values: map[string]string{"base-spec": "openapi.yaml", "revision-spec": "openapi.yaml"}}, root)
	if r.Valid || !strings.Contains(strings.Join(errorsOf(r), "|"), "scenario-file: Scenario or folder is required") {
		t.Errorf("want the scenarios to be required, got valid=%v %v", r.Valid, errorsOf(r))
	}
}

func TestBuild_CoverageQualityIsOneCommandOfTwoWords(t *testing.T) {
	root := repo(t)
	if err := os.MkdirAll(filepath.Join(root, "ws"), 0o755); err != nil {
		t.Fatal(err)
	}
	r := clibuild.Build(clibuild.Request{Command: "coverage quality", Values: map[string]string{
		"spec-file": "openapi.yaml", "workspace": "ws", "fail-on-gaps": "true",
	}}, root)
	if !r.Valid {
		t.Fatalf("want valid, errors: %v", errorsOf(r))
	}
	want := "clrsig coverage quality openapi.yaml --workspace ws --fail-on-gaps"
	if got := argvOf(r); got != want {
		t.Errorf("argv\n got %s\nwant %s", got, want)
	}
	if r.Argv[1] != "coverage" || r.Argv[2] != "quality" {
		t.Errorf("each word of the command is its own argument, got %q", r.Argv)
	}
	if !strings.Contains(r.Explanation.Parts[1].Token, "coverage quality") {
		t.Errorf("the explanation names the whole command, got %q", r.Explanation.Parts[1].Token)
	}
}

func TestBuild_CoverageQualityErrors(t *testing.T) {
	root := repo(t)
	r := clibuild.Build(clibuild.Request{Command: "coverage quality", Values: map[string]string{"spec-file": "openapi.yaml"}}, root)
	if r.Valid || !strings.Contains(strings.Join(errorsOf(r), "|"), "workspace: Workspace folder is required") {
		t.Errorf("want the workspace to be required, got valid=%v %v", r.Valid, errorsOf(r))
	}

	r = clibuild.Build(clibuild.Request{Command: "coverage quality", Values: map[string]string{"spec-file": "openapi.yaml", "workspace": "openapi.yaml"}}, root)
	if r.Valid || !strings.Contains(strings.Join(errorsOf(r), "|"), "must be an existing folder") {
		t.Errorf("a file is not a workspace, got valid=%v %v", r.Valid, errorsOf(r))
	}
}

func TestBuild_CoverageQualityQuotesAPathWithASpaceInEveryShell(t *testing.T) {
	root := repo(t)
	if err := os.MkdirAll(filepath.Join(root, "ws"), 0o755); err != nil {
		t.Fatal(err)
	}
	r := clibuild.Build(clibuild.Request{Command: "coverage quality", Values: map[string]string{
		"spec-file": "api v2/openapi copy.yaml", "workspace": "ws",
	}}, root)
	if !r.Valid {
		t.Fatalf("errors: %v", errorsOf(r))
	}
	if len(r.Renderings) == 0 {
		t.Fatal("no renderings")
	}
	for _, rd := range r.Renderings {
		if !strings.Contains(rd.Oneline, "clrsig coverage quality ") {
			t.Errorf("%s: the command words are missing: %s", rd.Shell, rd.Oneline)
		}
		i := strings.Index(rd.Oneline, "openapi copy.yaml")
		if i < 0 || !strings.ContainsAny(rd.Oneline[:i], `"'`) || !strings.ContainsAny(rd.Oneline[i:], `"'`) {
			t.Errorf("%s: the path with a space is not quoted: %s", rd.Shell, rd.Oneline)
		}
	}
}

func TestBuild_ReportSuggestionIsNamedAfterTheWholeCommand(t *testing.T) {
	root := repo(t)
	if err := os.MkdirAll(filepath.Join(root, "ws"), 0o755); err != nil {
		t.Fatal(err)
	}
	r := clibuild.Build(clibuild.Request{Command: "coverage quality", Values: map[string]string{
		"spec-file": "openapi.yaml", "workspace": "ws", "format": "html",
	}}, root)
	if len(r.Suggestions) != 1 || r.Suggestions[0].Value != "reports/coverage-quality-openapi.html" {
		t.Errorf("want reports/coverage-quality-openapi.html, got %+v", r.Suggestions)
	}
}

func warningsOf(r clibuild.Result) string {
	var out []string
	for _, m := range r.Messages {
		if m.Severity == clibuild.Warning {
			out = append(out, m.Text)
		}
	}
	return strings.Join(out, "|")
}

func TestBuild_CoverageResetWarnsItDeletesButStaysValid(t *testing.T) {
	root := repo(t)
	if err := os.MkdirAll(filepath.Join(root, "ws"), 0o755); err != nil {
		t.Fatal(err)
	}
	r := clibuild.Build(clibuild.Request{Command: "coverage reset", Values: map[string]string{"spec-file": "openapi.yaml", "workspace": "ws"}}, root)
	if !r.Valid {
		t.Fatalf("errors: %v", errorsOf(r))
	}
	if got := argvOf(r); got != "clrsig coverage reset openapi.yaml --workspace ws" {
		t.Errorf("argv %s", got)
	}
	if !strings.Contains(warningsOf(r), "deletes the coverage") {
		t.Errorf("want a warning that it deletes, got %v", r.Messages)
	}
}

func TestBuild_CoverageListNeedsTheWorkspace(t *testing.T) {
	root := repo(t)
	r := clibuild.Build(clibuild.Request{Command: "coverage list", Values: map[string]string{}}, root)
	if r.Valid || !strings.Contains(strings.Join(errorsOf(r), "|"), "workspace: Workspace folder is required") {
		t.Errorf("want the workspace to be required, got %v", errorsOf(r))
	}
}

func TestBuild_BundleCommands(t *testing.T) {
	root := repo(t)
	if err := os.WriteFile(filepath.Join(root, "bundle.yaml"), []byte("schemaVersion: \"1\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "ws"), 0o755); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name   string
		req    clibuild.Request
		argv   string
		warned string
	}{
		{"validate", clibuild.Request{Command: "bundle validate", Values: map[string]string{"bundle-file": "bundle.yaml", "spec": "openapi.yaml"}},
			"clrsig bundle validate bundle.yaml --spec openapi.yaml", ""},
		{"run warns it sends", clibuild.Request{Command: "bundle run", Values: map[string]string{"bundle-file": "bundle.yaml", "env": "ci", "seed": "7", "format": "github"}},
			"clrsig bundle run bundle.yaml --env ci --format github --seed 7", "sends whatever it says"},
		{"import", clibuild.Request{Command: "bundle import", Values: map[string]string{"bundle-file": "bundle.yaml", "workspace": "ws", "dry-run": "true"}},
			"clrsig bundle import bundle.yaml --workspace ws --dry-run", ""},
		{"import overwrite warns", clibuild.Request{Command: "bundle import", Values: map[string]string{"bundle-file": "bundle.yaml", "workspace": "ws", "on-conflict": "overwrite"}},
			"clrsig bundle import bundle.yaml --workspace ws --on-conflict overwrite", "without keeping a copy"},
		{"import rename is the default and not written", clibuild.Request{Command: "bundle import", Values: map[string]string{"bundle-file": "bundle.yaml", "workspace": "ws", "on-conflict": "rename"}},
			"clrsig bundle import bundle.yaml --workspace ws", ""},
		{"export", clibuild.Request{Command: "bundle export", Values: map[string]string{"workspace": "ws", "output": "out/bundle.yaml"}},
			"clrsig bundle export --workspace ws --output out/bundle.yaml", ""},
		{"export with secrets warns", clibuild.Request{Command: "bundle export", Values: map[string]string{"workspace": "ws", "keep-secrets": "true"}},
			"clrsig bundle export --workspace ws --keep-secrets", "secret values"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := clibuild.Build(c.req, root)
			if !r.Valid {
				t.Fatalf("errors: %v", errorsOf(r))
			}
			if got := argvOf(r); got != c.argv {
				t.Errorf("argv\n got %s\nwant %s", got, c.argv)
			}
			if c.warned == "" && !strings.Contains(c.name, "run") && warningsOf(r) != "" {
				t.Errorf("no warning expected, got %q", warningsOf(r))
			}
			if c.warned != "" && !strings.Contains(warningsOf(r), c.warned) {
				t.Errorf("want a warning with %q, got %q", c.warned, warningsOf(r))
			}
		})
	}
}

func TestBuild_GenerateOutputIsAFolderNotAReport(t *testing.T) {
	root := repo(t)
	r := clibuild.Build(clibuild.Request{Command: "generate", Values: map[string]string{
		"spec-file": "openapi.yaml", "output": "requests-new", "format": "json", "force": "true",
	}}, root)
	if !r.Valid {
		t.Fatalf("errors: %v", errorsOf(r))
	}
	if got := argvOf(r); got != "clrsig generate openapi.yaml --output requests-new --force --format json" {
		t.Errorf("argv %s", got)
	}
	if len(r.Suggestions) != 0 {
		t.Errorf("a folder of requests needs no report-file suggestion, got %+v", r.Suggestions)
	}
	if !strings.Contains(warningsOf(r), "replaces generated files") {
		t.Errorf("want a warning for the replace option, got %q", warningsOf(r))
	}

	r = clibuild.Build(clibuild.Request{Command: "generate", Values: map[string]string{"spec-file": "openapi.yaml", "output": "openapi.yaml"}}, root)
	if r.Valid || !strings.Contains(strings.Join(errorsOf(r), "|"), "must be a folder") {
		t.Errorf("a file is not a folder, got %v", errorsOf(r))
	}
}

func TestBuild_RequestWarnsItSendsAndTakesAnEnvironment(t *testing.T) {
	root := repo(t)
	if err := os.MkdirAll(filepath.Join(root, "requests"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "requests", "ping.yaml"), []byte("method: GET\nurl: http://x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := clibuild.Build(clibuild.Request{Command: "request", Values: map[string]string{
		"request-file": "requests/ping.yaml", "env": "environments/ci.yaml", "timeout": "5000",
	}}, root)
	if !r.Valid {
		t.Fatalf("errors: %v", errorsOf(r))
	}
	if got := argvOf(r); got != "clrsig request requests/ping.yaml --env environments/ci.yaml --timeout 5000" {
		t.Errorf("argv %s", got)
	}
	if !strings.Contains(warningsOf(r), "sends the request for real") {
		t.Errorf("want a warning that it sends, got %q", warningsOf(r))
	}
}

func TestBuild_InitAndItsWorkflowSubCommand(t *testing.T) {
	root := repo(t)
	r := clibuild.Build(clibuild.Request{Command: "init", Values: map[string]string{
		"folder": ".", "spec": "openapi.yaml", "base-url": "http://localhost:8080", "dry-run": "true",
	}}, root)
	if !r.Valid {
		t.Fatalf("errors: %v", errorsOf(r))
	}
	if got := argvOf(r); got != "clrsig init . --spec openapi.yaml --base-url http://localhost:8080 --dry-run" {
		t.Errorf("argv %s", got)
	}

	r = clibuild.Build(clibuild.Request{Command: "init", Values: map[string]string{}}, root)
	if !r.Valid || argvOf(r) != "clrsig init" {
		t.Errorf("every input of init is optional, got valid=%v %s %v", r.Valid, argvOf(r), errorsOf(r))
	}

	r = clibuild.Build(clibuild.Request{Command: "init github-actions", Values: map[string]string{"write": "true", "output": ".github/workflows/api.yml"}}, root)
	if !r.Valid || argvOf(r) != "clrsig init github-actions --write --output .github/workflows/api.yml" {
		t.Errorf("valid=%v argv %s %v", r.Valid, argvOf(r), errorsOf(r))
	}

	r = clibuild.Build(clibuild.Request{Command: "init github-actions", Values: map[string]string{"output": "x.yml"}}, root)
	if r.Valid || !strings.Contains(strings.Join(errorsOf(r), "|"), "--output needs save the workflow") {
		t.Errorf("--output only works with --write, got valid=%v %v", r.Valid, errorsOf(r))
	}
}

func TestBuild_ConfigShowTakesOneOfThreeCommands(t *testing.T) {
	root := repo(t)
	r := clibuild.Build(clibuild.Request{Command: "config show", Values: map[string]string{"command": "conform"}}, root)
	if !r.Valid || argvOf(r) != "clrsig config show conform" {
		t.Errorf("valid=%v argv %s %v", r.Valid, argvOf(r), errorsOf(r))
	}
	r = clibuild.Build(clibuild.Request{Command: "config show", Values: map[string]string{"command": "diff"}}, root)
	if r.Valid || !strings.Contains(strings.Join(errorsOf(r), "|"), "must be one of: conform, run, validate") {
		t.Errorf("config show does not cover diff, got valid=%v %v", r.Valid, errorsOf(r))
	}
}

func TestBuild_ImportTakesTheToolAndTheFileInThatOrder(t *testing.T) {
	root := repo(t)
	if err := os.WriteFile(filepath.Join(root, "collection.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := clibuild.Build(clibuild.Request{Command: "import", Values: map[string]string{
		"kind": "postman", "file": "collection.json", "output": "reqs", "dry-run": "true",
	}}, root)
	if !r.Valid || argvOf(r) != "clrsig import postman collection.json --output reqs --dry-run" {
		t.Errorf("valid=%v argv %s %v", r.Valid, argvOf(r), errorsOf(r))
	}
	r = clibuild.Build(clibuild.Request{Command: "import", Values: map[string]string{"kind": "postman", "file": "collection.json", "output": "requests"}}, root)
	if argvOf(r) != "clrsig import postman collection.json" {
		t.Errorf("the default folder is not written, got %s", argvOf(r))
	}
	r = clibuild.Build(clibuild.Request{Command: "import", Values: map[string]string{"kind": "swagger", "file": "collection.json"}}, root)
	if r.Valid || !strings.Contains(strings.Join(errorsOf(r), "|"), "must be one of: postman, insomnia") {
		t.Errorf("want a choice error, got valid=%v %v", r.Valid, errorsOf(r))
	}
	r = clibuild.Build(clibuild.Request{Command: "import", Values: map[string]string{"kind": "postman"}}, root)
	if r.Valid || !strings.Contains(strings.Join(errorsOf(r), "|"), "Export file is required") {
		t.Errorf("want the file to be required, got %v", errorsOf(r))
	}
}
