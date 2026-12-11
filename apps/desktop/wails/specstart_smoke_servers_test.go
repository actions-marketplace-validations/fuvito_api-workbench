package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"testing"
)

// The smoke scenarios made from the two shipped specs, run by the app against the servers they describe:
// the demo server answers as its spec says, and the conformance server's deliberate faults on reads fail.
func TestSmokeScenariosAgainstTheShippedServers(t *testing.T) {
	resetDemoState()
	for name, c := range map[string]struct {
		spec    string
		handler http.Handler
		steps   int
		failing []string
	}{
		"demo": {"help/demo-openapi.yaml", newDemoMux(), 11, nil},
		"conformance": {"help/conformance-openapi.yaml", newConformanceMux(), 7,
			[]string{"GET /categories", "GET /inventory", "GET /orders", "GET /status", "GET /widgets"}},
	} {
		t.Run(name, func(t *testing.T) {
			isolateHome(t)
			srv := httptest.NewServer(c.handler)
			defer srv.Close()
			spec, err := filepath.Abs(c.spec)
			if err != nil {
				t.Fatal(err)
			}
			folder := filepath.Join(t.TempDir(), name)
			ws := NewWorkspaceService()
			made := NewSpecStartService(ws).Create(SpecStartInputIO{Source: spec, Folder: folder, Server: srv.URL, Smoke: true})
			if made.Error != "" || made.SmokeSteps != c.steps {
				t.Fatalf("%d steps, %s", made.SmokeSteps, made.Error)
			}
			if _, err := ws.OpenWorkspaceByPath(folder); err != nil {
				t.Fatal(err)
			}
			scenarios := NewScenarioService(ws, NewSettingsService())
			ran := 0
			var failing []string
			for _, file := range made.Scenarios {
				result := scenarios.RunScenario(filepath.Join(folder, filepath.FromSlash(file)), "", 0)
				if result.Error != "" {
					t.Fatalf("%s: %s", file, result.Error)
				}
				for _, s := range result.Steps {
					ran++
					if !s.Passed {
						failing = append(failing, s.Label)
					}
				}
			}
			slices.Sort(failing)
			if ran != c.steps || !slices.Equal(failing, c.failing) {
				t.Errorf("ran %d steps; failing %v, want %v", ran, failing, c.failing)
			}
		})
	}
}
