package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const mcpIDSpec = `openapi: 3.0.3
info: {title: t, version: "1"}
paths:
  /thing:
    get:
      responses:
        "200":
          description: ok
          content:
            application/json:
              schema:
                type: object
                required: [id]
                properties: {id: {type: integer}}
`

// brokenProject writes files for a server that leaves out the required "id", so only the spec check
// can fail a run. SERVER in a file stands for its address.
func brokenProject(t *testing.T, files map[string]string) (dir string, hits *int) {
	t.Helper()
	hits = new(int)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		*hits++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(srv.Close)
	dir = t.TempDir()
	for name, text := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(strings.ReplaceAll(text, "SERVER", srv.URL)), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir, hits
}

const inlineStep = `
steps:
  - label: get thing
    request: {method: GET, url: "SERVER/thing"}
`

const titled = "schemaVersion: \"1\"\ntitle: s"

func runViaMCP(t *testing.T, args map[string]any) (string, bool) {
	t.Helper()
	return toolText(t, rpcExchange(t, callTool("run_scenario", args))[0])
}

func TestMCPRunScenarioChecksTheScenariosOwnSpec(t *testing.T) {
	// the relative path is read from the scenario's folder, not the folder the server runs in
	dir, _ := brokenProject(t, map[string]string{
		"specs/api.yaml":   mcpIDSpec,
		"scenarios/s.yaml": titled + "\nspecFile: ../specs/api.yaml" + inlineStep,
	})
	text, isErr := runViaMCP(t, map[string]any{"scenario": filepath.Join(dir, "scenarios", "s.yaml")})
	if isErr || !strings.Contains(text, "FAILED") || !strings.Contains(text, "CS-RESP-005") {
		t.Fatalf("the scenario's spec was not checked (isError=%v):\n%s", isErr, text)
	}
}

func TestMCPRunScenarioSpecFileArgumentReplacesTheScenarios(t *testing.T) {
	dir, _ := brokenProject(t, map[string]string{
		"api.yaml": mcpIDSpec,
		"s.yaml":   titled + "\nspecFile: not-there.yaml" + inlineStep,
	})
	text, isErr := runViaMCP(t, map[string]any{"scenario": filepath.Join(dir, "s.yaml"), "specFile": filepath.Join(dir, "api.yaml")})
	if isErr || !strings.Contains(text, "CS-RESP-005") {
		t.Fatalf("the argument's spec was not used (isError=%v):\n%s", isErr, text)
	}
}

func TestMCPRunScenarioRefusesASpecItCannotUse(t *testing.T) {
	dir, hits := brokenProject(t, map[string]string{
		"broken.yaml": "openapi: [",
		"plain.yaml":  titled + inlineStep,
		"own.yaml":    titled + "\nspecFile: not-there.yaml" + inlineStep,
	})
	for name, args := range map[string]map[string]any{
		"the scenario's spec is missing": {"scenario": filepath.Join(dir, "own.yaml")},
		"the argument is missing":        {"scenario": filepath.Join(dir, "plain.yaml"), "specFile": filepath.Join(dir, "no.yaml")},
		"the argument cannot be parsed":  {"scenario": filepath.Join(dir, "plain.yaml"), "specFile": filepath.Join(dir, "broken.yaml")},
	} {
		text, isErr := runViaMCP(t, args)
		if !isErr || !strings.Contains(text, "was not run") || strings.Contains(text, "PASS") {
			t.Errorf("%s: want an error and no pass (isError=%v):\n%s", name, isErr, text)
		}
	}
	if *hits != 0 {
		t.Errorf("nothing may be sent when the spec cannot be used; the server got %d requests", *hits)
	}
}

func TestMCPRunScenarioLoadsRequestRefs(t *testing.T) {
	dir, hits := brokenProject(t, map[string]string{
		"requests/thing.yaml": "schemaVersion: \"1\"\ntitle: thing\nmethod: GET\nurl: SERVER/thing\n",
		"scenarios/s.yaml":    titled + "\nsteps:\n  - label: by ref\n    requestRef: thing.yaml\n",
	})
	text, isErr := runViaMCP(t, map[string]any{"scenario": filepath.Join(dir, "scenarios", "s.yaml")})
	if isErr || !strings.Contains(text, "PASS  by ref") || *hits != 1 {
		t.Fatalf("the referenced request was not sent (isError=%v, hits=%d):\n%s", isErr, *hits, text)
	}
}
