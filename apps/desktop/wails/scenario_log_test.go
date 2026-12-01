package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fuvito/api-workbench/packages/core/history"
)

// twoEnvironments gives a workspace one scenario and two environments: "after" answers 500,
// "before" answers 200.
func twoEnvironments(t *testing.T) (ss *ScenarioService, dash *DashboardService, scen, before, after string) {
	t.Helper()
	ok := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	t.Cleanup(ok.Close)
	broken := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(500) }))
	t.Cleanup(broken.Close)
	ss, ws := newSS(t)
	env := func(name, base string) string {
		return writeFile(t, filepath.Join(ws.workspacePath, "environments", name+".yaml"),
			"schemaVersion: \"1\"\nname: "+name+"\nvariables:\n  - name: base\n    value: "+base+"\n")
	}
	before, after = env("before", ok.URL), env("after", broken.URL)
	scen = writeFile(t, filepath.Join(ws.workspacePath, "scenarios", "s.yaml"),
		strings.Replace(pingScenario("URL", ""), "URL/ping", `"{{base}}/ping"`, 1))
	return ss, NewDashboardService(ws, ss), scen, before, after
}

// counts shows the Workspace page's numbers as name=passed/failed/incomplete.
func counts(t *testing.T, dash *DashboardService) string {
	t.Helper()
	last := dash.lastRun()
	if last == nil {
		return ""
	}
	var parts []string
	for _, e := range last.Environments {
		text := e.Environment.Name + "=" + string(rune('0'+e.Passed)) + "/" + string(rune('0'+e.Failed)) + "/" + string(rune('0'+e.Incomplete))
		if e.Missing {
			text += " missing"
		}
		parts = append(parts, text)
	}
	return strings.Join(parts, "; ")
}

func TestAPassInAnotherEnvironmentKeepsTheFailure(t *testing.T) {
	ss, dash, scen, before, after := twoEnvironments(t)
	if r := ss.RunScenario(scen, after, 0); r.Passed || len(r.RunNotes) != 0 {
		t.Fatalf("after: %+v", r)
	}
	r := ss.RunScenario(scen, before, 0)
	if !r.Passed {
		t.Fatalf("before: %+v", r)
	}
	if len(r.RunNotes) != 1 || !strings.Contains(r.RunNotes[0], `Passed in "before".`) || !strings.Contains(r.RunNotes[0], `in "after" is a failure`) || strings.Contains(r.RunNotes[0], "changed") {
		t.Errorf("note: %q", r.RunNotes)
	}
	if got := counts(t, dash); got != "after=0/1/0; before=1/0/0" {
		t.Errorf("counts: %q", got)
	}
	runs := ss.GetScenarioRunHistory(10)
	e := runs[0].Environment
	if runs[0].Status != "passed" || e.State != "file" || e.Path != "environments/before.yaml" || e.Name != "before" || e.Temporary {
		t.Errorf("logged: %+v", runs[0])
	}
	if len(runs[0].Targets) != 1 || !strings.HasPrefix(runs[0].Targets[0], "http://127.0.0.1:") || strings.Count(runs[0].Targets[0], "/") != 2 {
		t.Errorf("targets: %v", runs[0].Targets)
	}
	// the note belongs to the moment of the run
	if msg := ss.SaveScenarioResult(scen, r); msg != "" {
		t.Fatal(msg)
	}
	if saved := ss.LoadScenarioResult(scen); saved == nil || len(saved.RunNotes) != 0 {
		t.Errorf("saved: %+v", saved)
	}

	// an edit between the runs is noted
	data, _ := os.ReadFile(scen)
	writeFile(t, scen, string(data)+"# edited\n")
	if r := ss.RunScenario(scen, before, 0); len(r.RunNotes) != 1 || !strings.Contains(r.RunNotes[0], "changed since that run") {
		t.Errorf("changed: %q", r.RunNotes)
	}

	// a deleted environment file keeps its result
	os.Remove(after)
	if got := counts(t, dash); got != "after=0/1/0 missing; before=1/0/0" {
		t.Errorf("deleted environment: %q", got)
	}
	// a deleted scenario is not counted
	os.Remove(scen)
	if last := dash.lastRun(); last != nil {
		t.Errorf("deleted scenario: %+v", last)
	}
}

func TestPartialAndNotRunDoNotClearAFailure(t *testing.T) {
	ss, dash, scen, _, after := twoEnvironments(t)
	ss.RunScenario(scen, after, 0)

	// nothing sent: every step skipped
	if r := ss.RunScenario(scen, after, 5); !r.NothingChecked || r.RunID == 0 {
		t.Fatalf("skipped: %+v", r)
	}
	// nothing sent: the spec cannot be used
	data, _ := os.ReadFile(scen)
	writeFile(t, scen, strings.Replace(string(data), "title: Ping flow", "title: Ping flow\nspecFile: gone.yaml", 1))
	if r := ss.RunScenario(scen, after, 0); r.Error == "" || r.RunID == 0 {
		t.Fatalf("spec: %+v", r)
	}
	// nothing sent: the scenario cannot be parsed
	writeFile(t, scen, "steps: [")
	if r := ss.RunScenario(scen, after, 0); r.Error == "" || r.RunID == 0 {
		t.Fatalf("parse: %+v", r)
	}
	writeFile(t, scen, string(data))

	runs := ss.GetScenarioRunHistory(10)
	var reasons []string
	for _, r := range runs[:3] {
		if r.Status != "not-run" || r.Passed || r.Environment.Path != "environments/after.yaml" {
			t.Errorf("not run: %+v", r)
		}
		reasons = append(reasons, r.NotRunReason)
	}
	if got := strings.Join(reasons, "; "); got != notRunUnreadableScenario+"; "+notRunUnusableSpec+"; "+notRunAllSkipped {
		t.Errorf("reasons: %q", got)
	}
	last := dash.lastRun()
	if got := counts(t, dash); got != "after=0/1/0" || last.Status != "not-run" || last.Environments[0].LastNotRun != 1 {
		t.Errorf("counts: %q %+v", got, last)
	}

	// an environment that cannot be used is logged under that file
	broken := writeFile(t, filepath.Join(filepath.Dir(after), "broken.yaml"), "variables: [")
	ss.RunScenario(scen, broken, 0)
	if r := ss.GetScenarioRunHistory(1)[0]; r.NotRunReason != notRunUnusableEnv || r.Environment.Name != "broken" {
		t.Errorf("broken environment: %+v", r)
	}
}

func TestAPartialPassDoesNotClearAFailure(t *testing.T) {
	var fail = true
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if fail && r.URL.Path == "/first" {
			w.WriteHeader(500)
		}
	}))
	defer srv.Close()
	ss, ws := newSS(t)
	step := func(name string) string {
		return "  - label: " + name + "\n    request:\n      method: GET\n      url: " + srv.URL + "/" + name +
			"\n    assertions:\n      - type: status\n        operator: eq\n        expected: 200\n"
	}
	scen := writeFile(t, filepath.Join(ws.workspacePath, "scenarios", "two.yaml"),
		"schemaVersion: \"1\"\ntitle: Two\nsteps:\n"+step("first")+step("second"))
	dash := NewDashboardService(ws, ss)
	ss.RunScenario(scen, "", 0)
	fail = false
	r := ss.RunScenario(scen, "", 1)
	if !r.Passed || len(r.RunNotes) != 1 || !strings.Contains(r.RunNotes[0], "Only part of the scenario ran, so the failure with no environment") {
		t.Fatalf("partial: %+v", r.RunNotes)
	}
	if got := dash.lastRun().Environments[0]; got.Failed != 1 || got.Environment.State != "none" {
		t.Errorf("still failed: %+v", got)
	}
	ss.RunScenario(scen, "", 0)
	if got := dash.lastRun().Environments[0]; got.Failed != 0 || got.Passed != 1 {
		t.Errorf("a full run clears it: %+v", got)
	}
}

func TestACancelledRunIsNotAFailureOfItsOwn(t *testing.T) {
	arrived, release := make(chan struct{}, 4), make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/bad" {
			w.WriteHeader(500)
			return
		}
		arrived <- struct{}{}
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(release)
	ss, ws := newSS(t)
	step := func(name string) string {
		return "  - label: " + name + "\n    failPolicy: continue\n    request:\n      method: GET\n      url: " + srv.URL + "/" + name +
			"\n    assertions:\n      - type: status\n        operator: eq\n        expected: 200\n"
	}
	run := func(name, steps string) string {
		path := writeFile(t, filepath.Join(ws.workspacePath, "scenarios", name+".yaml"), "schemaVersion: \"1\"\ntitle: "+name+"\nsteps:\n"+steps)
		done := make(chan ScenarioResultIO)
		go func() { done <- ss.RunScenario(path, "", 0) }()
		select {
		case <-arrived:
		case <-time.After(10 * time.Second):
			t.Fatal("the request did not arrive")
		}
		ss.CancelScenario()
		<-done
		return ss.GetScenarioRunHistory(1)[0].Status
	}
	if got := run("only-cancelled", step("slow")); got != "stopped" {
		t.Errorf("cancel alone: %q", got)
	}
	if got := run("failed-then-cancelled", step("bad")+step("slow")); got != "failed" {
		t.Errorf("a failure before the cancel counts: %q", got)
	}
	if !ss.GetScenarioRunHistory(1)[0].Cancelled {
		t.Error("the log must say it was cancelled")
	}
}

func TestAFailureDoesNotDropOutAfterManyRuns(t *testing.T) {
	ss, dash, scen, _, after := twoEnvironments(t)
	ss.RunScenario(scen, after, 0)
	store, err := openRunLog()
	if err != nil {
		t.Fatal(err)
	}
	other := writeFile(t, filepath.Join(filepath.Dir(scen), "other.yaml"), "x")
	for range 520 {
		if _, err := store.RecordScenarioRun(history.ScenarioRunRecord{
			WorkspacePath: ss.workspace.workspacePath, ScenarioPath: other, Status: history.RunPassed, Passed: true,
			Environment: history.RunEnvironment{State: history.EnvFile, Path: "environments/before.yaml", Name: "before"},
		}); err != nil {
			t.Fatal(err)
		}
	}
	store.Close()
	if got := counts(t, dash); !strings.HasPrefix(got, "after=0/1/0") {
		t.Errorf("the old failure must still count: %q", got)
	}
}

// Nothing the run log or its key holds may give away a secret.
func TestRunLogHoldsNoSecret(t *testing.T) {
	const secret = "s3cret-Value-91xQ"
	t.Setenv("CLRSIG_TEST_SECRET", secret)
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	srv.Close() // every request fails, with its address in the error
	ss, ws := newSS(t)
	envPath := writeFile(t, filepath.Join(ws.workspacePath, "environments", "e.yaml"),
		"schemaVersion: \"1\"\nname: e\nvariables:\n  - name: token\n    value: ${CLRSIG_TEST_SECRET}\n    secret: true\n")
	for name, url := range map[string]string{
		"path": srv.URL + "/{{token}}", "query": srv.URL + "/?k={{token}}",
		"host": "http://{{token}}.invalid/", "user": "http://u:{{token}}@127.0.0.1:1/",
	} {
		scen := writeFile(t, filepath.Join(ws.workspacePath, "scenarios", name+".yaml"),
			strings.Replace(pingScenario("URL", ""), "URL/ping", `"`+url+`"`, 1)+"# "+secret+"\n")
		ss.RunScenario(scen, envPath, 0)
	}
	// a parse error can quote the file, so only a fixed reason is logged
	bad := writeFile(t, filepath.Join(ws.workspacePath, "scenarios", "bad.yaml"), "schemaVersion: \"1\"\ntitle: t\nsteps: "+secret+"\n")
	if r := ss.RunScenario(bad, "", 0); r.Error == "" {
		t.Fatalf("should not parse: %+v", r)
	}
	dbPath, err := history.DefaultPath()
	if err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(filepath.Dir(dbPath), "history.*"))
	if err != nil || len(files) < 2 {
		t.Fatalf("database and key: %v %v", files, err)
	}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(bytes.ToLower(data), bytes.ToLower([]byte(secret))) {
			i := bytes.Index(bytes.ToLower(data), bytes.ToLower([]byte(secret)))
			t.Errorf("%s holds the secret: …%q…", filepath.Base(f), data[max(0, i-80):min(len(data), i+40)])
		}
	}
	redacted := false
	for _, r := range ss.GetScenarioRunHistory(10) {
		redacted = redacted || strings.Join(r.Targets, "") == "[redacted]"
	}
	if !redacted {
		t.Error("a host holding a secret must be logged as [redacted]")
	}
}
