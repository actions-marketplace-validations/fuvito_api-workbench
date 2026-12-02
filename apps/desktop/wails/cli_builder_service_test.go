package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const cliTestScenario = `schemaVersion: "1"
title: Ping flow
steps:
  - label: Ping
    request:
      method: GET
      url: "{{baseUrl}}/ping"
    assertions:
      - type: status
        operator: eq
        expected: 200
`

const cliTestEnv = `schemaVersion: "1"
name: ci
variables:
  - name: baseUrl
    value: "${API_BASE_URL}"
`

const cliTestSpec = `openapi: "3.0.3"
info:
  title: Svc
  version: "1.0.0"
paths:
  /ping:
    get:
      responses:
        "200":
          description: OK
`

func cliWorkspace(t *testing.T) (*CliBuilderService, string) {
	t.Helper()
	isolateHome(t)
	root := t.TempDir()
	files := map[string]string{
		".git/HEAD":                "ref: refs/heads/main\n",
		"scenarios/ping.yaml":      cliTestScenario,
		"scenarios/sub/other.json": `{"schemaVersion":"1","title":"x","steps":[]}`,
		"environments/ci.yaml":     cliTestEnv,
		"requests/ping.yaml":       "method: GET\nurl: http://x\n",
		"api/openapi.yaml":         cliTestSpec,
		"notes.yaml":               "just: notes\n",
		"node_modules/x/spec.yaml": cliTestSpec,
	}
	for name, content := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ws := newWS(t, root)
	return NewCliBuilderService(ws), root
}

func TestCliBuilder_Catalog(t *testing.T) {
	svc, _ := cliWorkspace(t)
	cat := svc.GetCliCatalog()
	names := []string{}
	const all = "text,json,junit,html,markdown"
	const coverage = "text,json,csv,markdown,html"
	// Commands without an entry here have no format input.
	formats := map[string]string{
		"run": all, "conform": all, "diff": all, "validate": "text,json", "impact": "text,json",
		"coverage list": coverage, "coverage quality": coverage, "bundle run": "text,json,junit,html,markdown,github",
		"generate": "text,json", "request": "text,json", "import": "text,json",
	}
	sections := map[string]string{
		"run": "Run and check", "conform": "Run and check", "validate": "Run and check",
		"diff": "Changes", "impact": "Changes",
		"coverage list": "Coverage", "coverage quality": "Coverage", "coverage reset": "Coverage",
		"bundle validate": "Files and setup", "bundle run": "Files and setup", "bundle import": "Files and setup",
		"bundle export": "Files and setup", "generate": "Files and setup", "request": "Files and setup",
		"init": "Files and setup", "init github-actions": "Files and setup", "config show": "Files and setup", "import": "Files and setup",
	}
	for _, c := range cat {
		names = append(names, c.Name)
		if c.Goal == "" || len(c.ExitCodes) == 0 || len(c.Inputs) == 0 {
			t.Errorf("%s: catalog entry incomplete: %+v", c.Name, c)
		}
		if c.Section != sections[c.Name] {
			t.Errorf("%s: section = %q, want %q", c.Name, c.Section, sections[c.Name])
		}
		have := map[string]CliInputIO{}
		for _, in := range c.Inputs {
			have[in.Name] = in
		}
		format, hasFormat := have["format"]
		want, wantsFormat := formats[c.Name]
		if hasFormat != wantsFormat || (hasFormat && (strings.Join(format.Enum, ",") != want || format.Default != "text")) {
			t.Errorf("%s: format input = %+v, want %q", c.Name, format, want)
		}
		if out, ok := have["output"]; ok && out.Kind != "outputFile" && out.Kind != "outputDir" {
			t.Errorf("%s: output input = %+v", c.Name, out)
		}
	}
	want := "run,conform,validate,diff,impact,coverage list,coverage quality,coverage reset," +
		"bundle validate,bundle run,bundle import,bundle export,generate,request,init,init github-actions,config show,import"
	if strings.Join(names, ",") != want {
		t.Errorf("commands = %v", names)
	}
}

func TestCliBuilder_NotesExplainCommandsWithoutAForm(t *testing.T) {
	svc, _ := cliWorkspace(t)
	notes := svc.GetCliNotes()
	names := []string{}
	for _, n := range notes {
		names = append(names, n.Name)
		if n.Goal == "" || n.Why == "" || len(n.Example) == 0 {
			t.Errorf("%s: note incomplete: %+v", n.Name, n)
		}
	}
	if strings.Join(names, ",") != "mcp,telemetry" {
		t.Errorf("notes = %v", names)
	}
}

func TestCliBuilder_ContextListsWorkspaceFiles(t *testing.T) {
	svc, root := cliWorkspace(t)
	ctx := svc.GetCliContext()

	if ctx.Workspace != root || ctx.RunFrom != root {
		t.Errorf("workspace/runFrom = %q / %q, want %q (it has .git)", ctx.Workspace, ctx.RunFrom, root)
	}
	labels := func(fs []CliFileIO) string {
		var out []string
		for _, f := range fs {
			out = append(out, f.Label)
		}
		return strings.Join(out, ",")
	}
	if got := labels(ctx.Scenarios); got != "scenarios/ping.yaml,scenarios/sub/other.json" {
		t.Errorf("scenarios = %s", got)
	}
	if got := labels(ctx.ScenarioFolders); got != "scenarios/ — 2 scenarios,scenarios/sub/ — 1 scenario" {
		t.Errorf("scenario folders = %s", got)
	}
	if got := labels(ctx.Environments); got != "environments/ci.yaml" {
		t.Errorf("environments = %s", got)
	}
	if got := labels(ctx.Requests); got != "requests/ping.yaml" {
		t.Errorf("requests = %q", got)
	}
	if got := labels(ctx.Specs); got != "api/openapi.yaml" {
		t.Errorf("specs = %s (notes.yaml is not a spec, node_modules is skipped)", got)
	}
}

func TestCliBuilder_NoWorkspace(t *testing.T) {
	isolateHome(t)
	svc := NewCliBuilderService(newWS(t, ""))
	ctx := svc.GetCliContext()
	if ctx.Workspace != "" || len(ctx.Scenarios) != 0 || ctx.Scenarios == nil {
		t.Errorf("empty workspace should give empty, non-nil lists: %+v", ctx)
	}
}

func TestCliBuilder_Build(t *testing.T) {
	svc, root := cliWorkspace(t)
	out := svc.BuildCliCommand(CliBuildInput{
		Command: "run",
		Values: map[string]string{
			"scenario-file": filepath.Join(root, "scenarios", "ping.yaml"),
			"env":           filepath.Join(root, "environments", "ci.yaml"),
			"spec":          filepath.Join(root, "api", "openapi.yaml"),
			"coverage":      "true",
		},
	})
	if !out.Valid {
		t.Fatalf("messages: %+v", out.Messages)
	}
	if got := strings.Join(out.Argv, " "); got != "clrsig run scenarios/ping.yaml --env environments/ci.yaml --spec api/openapi.yaml --coverage" {
		t.Errorf("argv = %s", got)
	}
	if len(out.Renderings) != 3 || out.Renderings[0].Shell != "bash" {
		t.Errorf("renderings = %+v", out.Renderings)
	}
	if len(out.Needs) != 1 || out.Needs[0].Name != "API_BASE_URL" {
		t.Errorf("needs = %+v", out.Needs)
	}
	if out.Explanation.Goal != "Run scenarios (a file or a whole folder)" || len(out.Explanation.Parts) < 4 {
		t.Errorf("explanation = %+v", out.Explanation)
	}
}

func TestCliBuilder_BuildSuggestsReportFile(t *testing.T) {
	svc, root := cliWorkspace(t)
	out := svc.BuildCliCommand(CliBuildInput{
		Command: "run",
		Values: map[string]string{
			"scenario-file": filepath.Join(root, "scenarios", "ping.yaml"),
			"format":        "html",
		},
	})
	if !out.Valid {
		t.Fatalf("messages: %+v", out.Messages)
	}
	if len(out.Suggestions) != 1 || out.Suggestions[0].Field != "output" || out.Suggestions[0].Value != "reports/run-ping.html" {
		t.Errorf("suggestions = %+v", out.Suggestions)
	}
	if got := strings.Join(out.Argv, " "); got != "clrsig run scenarios/ping.yaml --format html" {
		t.Errorf("argv = %s", got)
	}
}

func TestCliBuilder_BuildReportsProblems(t *testing.T) {
	svc, _ := cliWorkspace(t)
	out := svc.BuildCliCommand(CliBuildInput{Command: "run", Values: map[string]string{"scenario-file": "missing.yaml"}})
	if out.Valid || len(out.Messages) == 0 || out.Messages[0].Severity != "error" {
		t.Errorf("want an error message, got %+v", out)
	}
	if out.Argv == nil || out.Renderings == nil || out.Needs == nil || out.Explanation.Parts == nil {
		t.Error("lists must be non-nil so the UI can iterate them")
	}
}

// The screenshots of the builder are made from the real catalog, not from a hand-written copy
// of it. Run `UPDATE_CLI_FIXTURE=1 go test -run TestCliCatalogFixture` in apps/desktop/wails
// after the catalog changes; without it the test fails when the file is out of date.
func TestCliCatalogFixtureIsCurrent(t *testing.T) {
	svc, _ := cliWorkspace(t)
	got, err := json.MarshalIndent(map[string]any{"catalog": svc.GetCliCatalog(), "notes": svc.GetCliNotes()}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	got = append(got, '\n')
	path := filepath.Join("..", "e2e", "fixtures", "cli-catalog.json")
	if os.Getenv("UPDATE_CLI_FIXTURE") == "1" {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v: run with UPDATE_CLI_FIXTURE=1 to create it", err)
	}
	norm := func(b []byte) string { return strings.ReplaceAll(string(b), "\r\n", "\n") }
	if norm(want) != norm(got) {
		t.Errorf("%s is out of date: run `UPDATE_CLI_FIXTURE=1 go test -run TestCliCatalogFixtureIsCurrent` in apps/desktop/wails", path)
	}
}
