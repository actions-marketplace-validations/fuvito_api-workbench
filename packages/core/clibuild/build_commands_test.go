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
