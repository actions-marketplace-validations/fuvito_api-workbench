package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The app and clrsig run keep one environment's results under the same name, and a pass with one
// does not clear a failure with the other.
func TestCoveragePerEnvironmentFromTheAppAndTheCLI(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the CLI")
	}
	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer good.Close()
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(500) }))
	defer bad.Close()
	folder := t.TempDir()
	files := map[string]string{
		"specs/api.yaml":           "openapi: 3.0.3\ninfo: {title: A, version: '1'}\npaths:\n  /a:\n    get:\n      responses: {'200': {description: ok}}\n",
		"environments/after.yaml":  "schemaVersion: \"1\"\nname: After\nvariables:\n  - name: baseUrl\n    value: " + bad.URL + "\n",
		"environments/before.yaml": "schemaVersion: \"1\"\nname: Before\nvariables:\n  - name: baseUrl\n    value: " + good.URL + "\n",
		"scenarios/a.yaml":         "schemaVersion: \"1\"\ntitle: A\nspecFile: ../specs/api.yaml\nsteps:\n  - label: get\n    request:\n      schemaVersion: \"1\"\n      method: GET\n      url: \"{{baseUrl}}/a\"\n    assertions:\n      - type: status\n        expected: 200\n",
	}
	for name, content := range files {
		path := filepath.Join(folder, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cli := filepath.Join(t.TempDir(), "clrsig.exe")
	build := exec.Command("go", "build", "-o", cli, ".")
	build.Dir = filepath.Join("..", "..", "cli")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	isolateHome(t)
	// clrsig, with the failing environment, first
	run := exec.Command(cli, "run", "scenarios/a.yaml", "--env", "environments/after.yaml", "--workspace", ".")
	run.Dir = folder
	if out, err := run.CombinedOutput(); err == nil {
		t.Fatalf("it should fail:\n%s", out)
	}
	ws := NewWorkspaceService()
	if _, err := ws.OpenWorkspaceByPath(folder); err != nil {
		t.Fatal(err)
	}
	scenarios := NewScenarioService(ws, NewSettingsService())
	// the app, with the working one, afterwards
	if r := scenarios.RunScenario(filepath.Join(folder, "scenarios", "a.yaml"), filepath.Join(folder, "environments", "before.yaml"), 0); !r.Passed {
		t.Fatalf("%+v", r)
	}
	acc, err := scenarios.GetAccumulatedCoverage("specs/api.yaml")
	if err != nil || acc == nil {
		t.Fatal(acc, err)
	}
	var keys []string
	for _, e := range acc.Environments {
		keys = append(keys, e.Key)
	}
	if !slices.Equal(keys, []string{"environments/after.yaml", "environments/before.yaml"}) {
		t.Errorf("environments %v", keys)
	}
	if res := acc.OperationResults["GET /a"]; res.LastPassed || !slices.Equal(res.FailedIn, []string{"environments/after.yaml"}) {
		t.Errorf("all environments: %+v", res)
	}
	if report := scenarios.ExportCoverageReport("specs/api.yaml", "csv", "environments/before.yaml"); !strings.Contains(report.Content, "GET,/a,Covered,Pass") {
		t.Errorf("%+v", report)
	}
	over := NewDashboardService(ws, scenarios).GetWorkspaceOverview()
	if len(over.Specs) != 1 || len(over.Specs[0].Coverage) != 1 || over.Specs[0].Coverage[0].Failing != 1 {
		t.Errorf("the Workspace page agrees: %+v", over.Specs)
	}
	list := exec.Command(cli, "coverage", "list", "--workspace", ".")
	list.Dir = folder
	if out, err := list.CombinedOutput(); err != nil || !strings.Contains(string(out), "Failing 1") {
		t.Errorf("clrsig agrees: %v\n%s", err, out)
	}
}
