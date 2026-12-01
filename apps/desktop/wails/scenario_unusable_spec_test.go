package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/domain"
)

func TestScenarioRunSendsNothingWhenItsSpecCannotBeUsed(t *testing.T) {
	ss, ws := newSS(t)
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits++ }))
	defer srv.Close()
	path := writeFile(t, filepath.Join(ws.workspacePath, "scenarios", "typo.yaml"),
		strings.Replace(pingScenario(srv.URL, ""), "title: Ping flow", "title: Typo\nspecFile: ../specs/not-there.yaml", 1))

	for _, from := range []int{0, 1} {
		r := ss.RunScenario(path, "", from)
		if r.Passed || !strings.Contains(r.Error, "nothing was sent") || r.Title != "Typo" {
			t.Errorf("from step %d: %+v", from, r)
		}
	}
	if hits != 0 {
		t.Errorf("no request may be sent, the server got %d", hits)
	}
}

// Without this, an export would leave the refused scenario out, or show its last passing run.
func TestExportShowsARefusedRunAsFailed(t *testing.T) {
	ss, ws := newSS(t)
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer srv.Close()
	path := writeFile(t, filepath.Join(ws.workspacePath, "scenarios", "s.yaml"), pingScenario(srv.URL, ""))
	if r := ss.RunScenario(path, "", 0); !r.Passed {
		t.Fatalf("the first run should pass: %+v", r)
	}
	writeFile(t, path, strings.Replace(pingScenario(srv.URL, ""), "title: Ping flow", "title: Ping flow\nspecFile: gone.yaml", 1))
	if r := ss.RunScenario(path, "", 0); r.Passed {
		t.Fatalf("the second run must be refused: %+v", r)
	}
	for format, passed := range map[string]string{"text": "PASSED", "json": `"passed": true`, "junit": `failures="0" errors="0"`, "html": ">PASSED<", "markdown": "**PASSED**"} {
		out := ss.ExportRunReport(format, []string{path})
		if out.Error != "" || !strings.Contains(out.Content, "nothing was sent") || strings.Contains(out.Content, passed) {
			t.Errorf("%s: error %q, want a failure with its reason:\n%s", format, out.Error, out.Content)
		}
	}

	writeFile(t, path, "steps: [")
	if r := ss.RunScenario(path, "", 0); r.Error == "" {
		t.Fatal("a broken file should not run")
	}
	if out := ss.ExportRunReport("text", []string{path}); out.Error == "" {
		t.Errorf("nothing ran, so there is nothing to export: %s", out.Content)
	}
}

func TestScenarioRunThatSendsNothingIsNotAPass(t *testing.T) {
	ss, ws := newSS(t)
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer srv.Close()
	path := writeFile(t, filepath.Join(ws.workspacePath, "scenarios", "n.yaml"), pingScenario(srv.URL, ""))
	r := ss.RunScenario(path, "", 99)
	if r.Passed || !r.NothingChecked || r.Error != "" {
		t.Errorf("every step skipped: %+v", r)
	}
	if out := ss.ExportRunReport("text", []string{path}); !strings.Contains(out.Content, "NOTHING CHECKED") {
		t.Errorf("export: %q %s", out.Error, out.Content)
	}
	if log := ss.GetScenarioRunHistory(10); len(log) != 1 || log[0].Status != "not-run" || log[0].Passed || len(log[0].Targets) != 0 {
		t.Errorf("a run that sent nothing is logged as not run, never as a pass: %+v", log)
	}
}

func TestScenarioStepWithNoResponseIsExplained(t *testing.T) {
	ss, ws := newSS(t)
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	srv.Close()
	path := writeFile(t, filepath.Join(ws.workspacePath, "scenarios", "d.yaml"), pingScenario(srv.URL, ""))
	r := ss.RunScenario(path, "", 0)
	if len(r.Steps) != 1 || r.Steps[0].Explanation == nil || r.Steps[0].Explanation.ID != "CS-NET-002" || r.Steps[0].Error == "" {
		t.Errorf("%+v", r.Steps)
	}
}

// The explanation goes to the screen, not into the history, which keeps what the server sent.
func TestSingleRequestExplainsA401(t *testing.T) {
	rs, _ := newRS(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusUnauthorized) }))
	defer srv.Close()
	out := rs.Execute(RequestInput{Method: "GET", URL: srv.URL})
	if out.StatusCode != 401 || out.Error != "" || out.Explanation == nil || out.Explanation.ID != "CS-HINT-003" {
		t.Errorf("%+v", out)
	}
}

// B-181 in the app: the request screen and a scenario send nothing that uses an unset ${NAME}.
func TestAppSendsNoUnsetEnvironmentReference(t *testing.T) {
	os.Unsetenv("CLRSIG_TEST_UNSET")
	var hits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits.Add(1) }))
	defer srv.Close()
	env := &domain.Environment{SchemaVersion: domain.CurrentSchemaVersion, Name: "e", Variables: []domain.EnvironmentVariable{{Name: "token", Value: "${CLRSIG_TEST_UNSET}"}}}

	rs, rws := newRS(t)
	rws.activeEnv = env
	out := rs.Execute(RequestInput{Method: "POST", URL: srv.URL, Headers: []HeaderIO{{Name: "X-T", Value: "{{token}}"}}})
	if hits.Load() != 0 || out.ErrorKind != errorNotSent || !strings.Contains(out.Error, "CLRSIG_TEST_UNSET is not set") {
		t.Errorf("request screen: %d sent, %q %q", hits.Load(), out.ErrorKind, out.Error)
	}

	ss, ws := newSS(t)
	ws.activeEnv = env
	path := writeFile(t, filepath.Join(ws.workspacePath, "scenarios", "u.yaml"), pingScenario(srv.URL+"/{{token}}", ""))
	r := ss.RunScenario(path, "", 0)
	if hits.Load() != 0 || r.Passed || len(r.Steps) != 1 || !strings.Contains(r.Steps[0].Error, "CLRSIG_TEST_UNSET is not set") {
		t.Errorf("scenario: %d sent, %+v", hits.Load(), r)
	}
}
