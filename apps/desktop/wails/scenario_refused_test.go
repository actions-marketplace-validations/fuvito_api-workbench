package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A run that cannot start has no steps. Sent to the app as null, the Setup result went blank, also
// when read back from a result saved by an earlier version.
func TestARefusedRunHasAnEmptyListOfSteps(t *testing.T) {
	ss, ws := newSS(t)
	path := writeFile(t, filepath.Join(ws.workspacePath, "scenarios", "s.yaml"), strings.Replace(pingScenario("URL", ""), "title:", "specFile: gone.yaml\ntitle:", 1))

	r := ss.RunScenario(path, "", 0)
	data, err := json.Marshal(r)
	if err != nil || r.Error == "" || !strings.Contains(string(data), `"steps":[]`) {
		t.Fatalf("%v %s", err, data)
	}

	if msg := ss.SaveScenarioResult(path, r); msg != "" {
		t.Fatal(msg)
	}
	cache, err := ss.resultCachePath(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cache, []byte(`{"title":"s","steps":null,"error":"could not"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if got := ss.LoadScenarioResult(path); got == nil || got.Steps == nil {
		t.Errorf("a saved result: %+v", got)
	}
}
