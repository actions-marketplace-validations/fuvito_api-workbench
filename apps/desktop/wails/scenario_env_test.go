package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/domain"
)

// B-188: a chosen environment that cannot be used must stop the run. Falling back to the active
// environment can pass against another system than the one chosen.
func TestScenarioRunSendsNothingWhenTheChosenEnvironmentCannotBeUsed(t *testing.T) {
	var hits atomic.Int64
	active := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits.Add(1) }))
	defer active.Close()
	ss, ws := newSS(t)
	ws.activeEnv = &domain.Environment{SchemaVersion: domain.CurrentSchemaVersion, Name: "active", Variables: []domain.EnvironmentVariable{{Name: "base", Value: active.URL}}}
	path := writeFile(t, filepath.Join(ws.workspacePath, "scenarios", "e.yaml"), strings.Replace(pingScenario("URL", ""), "URL/ping", `"{{base}}/ping"`, 1))

	broken := writeFile(t, filepath.Join(ws.workspacePath, "environments", "after.yaml"), "variables: [")
	missing := filepath.Join(ws.workspacePath, "environments", "gone.yaml")

	for name, envPath := range map[string]string{"cannot be parsed": broken, "does not exist": missing} {
		r := ss.RunScenario(path, envPath, 0)
		if r.Passed || !strings.Contains(r.Error, "nothing was sent") || !strings.Contains(r.Error, filepath.Base(envPath)) || r.Title != "Ping flow" {
			t.Errorf("%s: %+v", name, r)
		}
		if out := ss.ExportRunReport("text", []string{path}); !strings.Contains(out.Content, "nothing was sent") {
			t.Errorf("%s: the export must show the refused run: %q %s", name, out.Error, out.Content)
		}
	}
	if got := hits.Load(); got != 0 {
		t.Errorf("no request may be sent, the active environment's server got %d", got)
	}
}

// The Run Log shows a saved result's detail only in the row whose ID it carries.
func TestScenarioResultCarriesItsRunLogID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer srv.Close()
	ss, ws := newSS(t)
	path := writeFile(t, filepath.Join(ws.workspacePath, "scenarios", "i.yaml"), pingScenario(srv.URL, ""))
	first, second := ss.RunScenario(path, "", 0), ss.RunScenario(path, "", 0)
	if msg := ss.SaveScenarioResult(path, second); msg != "" {
		t.Fatal(msg)
	}
	log := ss.GetScenarioRunHistory(2)
	if len(log) != 2 || first.RunID == 0 || first.RunID != log[1].ID || second.RunID != log[0].ID {
		t.Fatalf("first %d, second %d, log %+v", first.RunID, second.RunID, log)
	}
	if saved := ss.LoadScenarioResult(path); saved == nil || saved.RunID != second.RunID {
		t.Errorf("saved result: %+v", saved)
	}
	if skipped := ss.RunScenario(path, "", 99); skipped.RunID <= second.RunID {
		t.Errorf("a run that sent nothing is logged too: %+v", skipped)
	}
}
