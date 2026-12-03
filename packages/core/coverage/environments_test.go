package coverage_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/fuvito/api-workbench/packages/core/coverage"
	"github.com/fuvito/api-workbench/packages/core/openapi"
	"github.com/fuvito/api-workbench/packages/core/reporting"
)

const spec = "https://shop.test/openapi.yaml"

func run(env string, at int, results map[string]bool) coverage.Run {
	cr := &openapi.ScenarioCoverageResult{Total: 3}
	for path, passed := range results {
		op := openapi.CoveredOperation{Method: "GET", Path: path}
		cr.Exercised = append(cr.Exercised, op)
		cr.ExercisedResults = append(cr.ExercisedResults, openapi.ExercisedResult{CoveredOperation: op, Passed: passed, StatusCodes: []int{200}})
	}
	return coverage.Run{Environment: env, Passed: true, Coverage: cr, At: time.Date(2026, 12, 1, at, 0, 0, 0, time.UTC)}
}

func record(t *testing.T, ws string, runs ...coverage.Run) {
	t.Helper()
	for _, r := range runs {
		stored := coverage.Load(ws, spec)
		stored.Record(r)
		if err := coverage.Save(ws, stored); err != nil {
			t.Fatal(err)
		}
	}
}

func report(ws string) coverage.Report {
	return coverage.BuildReport(coverage.Load(ws, spec), []string{"GET /a", "GET /b", "GET /c"})
}

const after, before = "environments/after.yaml", "environments/before.yaml"

func TestAPassInOneEnvironmentDoesNotClearAFailureInAnother(t *testing.T) {
	ws := t.TempDir()
	record(t, ws, run(after, 1, map[string]bool{"/a": false}), run(before, 2, map[string]bool{"/a": true, "/b": true}))

	all := report(ws)
	if o := all.Outcomes(); o.Passing != 1 || o.Failing != 1 || o.Covered != 2 {
		t.Errorf("all environments: %+v", o)
	}
	a := all.OperationResults["GET /a"]
	if a.LastPassed || !slices.Equal(a.FailedIn, []string{after}) || a.LastRunAt.Hour() != 1 {
		t.Errorf("GET /a: %+v", a)
	}
	if listed := coverage.ListAll(ws); len(listed) != 1 || listed[0].Outcomes().Failing != 1 {
		t.Errorf("the list agrees: %+v", listed)
	}
	for env, want := range map[string]coverage.Outcomes{
		after:  {Total: 3, Covered: 2, NotCovered: 1, Failing: 1, NoResult: 1},
		before: {Total: 3, Covered: 2, NotCovered: 1, Passing: 2},
	} {
		in, err := all.In(env)
		if err != nil || in.Outcomes() != want {
			t.Errorf("%s: %+v %v", env, in.Outcomes(), err)
		}
	}
	if _, err := all.In("environments/prod.yaml"); err == nil || !strings.Contains(err.Error(), after) {
		t.Errorf("an unknown environment names the known ones: %v", err)
	}

	only, _ := all.In(after)
	csv := string(reporting.ContractsCSV(only, nil))
	if !strings.Contains(csv, "Not run in this environment") || !strings.Contains(csv, after) {
		t.Errorf("%s", csv)
	}
	md := string(reporting.ContractsMarkdown(spec, all, nil, time.Now()))
	if !strings.Contains(md, "does not clear a failure") || !strings.Contains(md, "Fail in environments/after.yaml") {
		t.Errorf("%s", md)
	}
	html, err := reporting.ContractsHTML(spec, all, nil, time.Now())
	if err != nil || !strings.Contains(string(html), "in environments/after.yaml") {
		t.Errorf("%v", err)
	}

	// a later pass in the same environment is its current result
	record(t, ws, run(after, 3, map[string]bool{"/a": true}))
	if o := report(ws).Outcomes(); o.Failing != 0 || o.Passing != 2 {
		t.Errorf("fixed in after: %+v", o)
	}
}

// A file written before results were kept per environment reads as it did, and says so once there is
// something beside it.
func TestAFileWithoutEnvironments(t *testing.T) {
	ws := t.TempDir()
	old := `{"specFile":"` + spec + `","exercised":["GET /a","GET /b"],"totalOps":3,"totalRuns":1,"passedRuns":0,"failedRuns":1,"lastRunAt":"2026-11-01T00:00:00Z",
"operationResults":{"GET /a":{"lastPassed":false,"lastRunAt":"2026-11-01T00:00:00Z"},"GET /b":{"lastPassed":false,"lastRunAt":"2026-11-01T00:00:00Z"}}}`
	if err := os.MkdirAll(coverage.DirPath(ws), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(coverage.DirPath(ws), coverage.Key(spec)), []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	if r := report(ws); r.Outcomes().Failing != 2 || len(r.Environments) != 0 {
		t.Errorf("%+v %v", r.Outcomes(), r.Environments)
	}
	record(t, ws, run(before, 1, map[string]bool{"/a": true}))
	r := report(ws)
	if o := r.Outcomes(); o.Passing != 1 || o.Failing != 1 {
		t.Errorf("the operation run again is current, the other stays: %+v", o)
	}
	if len(r.Environments) != 2 || r.Environments[1].Key != coverage.Unrecorded || len(r.Environments[1].OperationResults) != 1 {
		t.Errorf("%+v", r.Environments)
	}
}

// A release before this one writes only the combined result and knows no environments.
func TestANewerUnrecordedFailureCounts(t *testing.T) {
	ws := t.TempDir()
	record(t, ws, run(after, 1, map[string]bool{"/a": true}))
	stored := coverage.Load(ws, spec)
	stored.OperationResults["GET /a"] = coverage.OperationResult{LastPassed: false, LastRunAt: time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)}
	if err := coverage.Save(ws, stored); err != nil {
		t.Fatal(err)
	}
	a := report(ws).OperationResults["GET /a"]
	if a.LastPassed || !slices.Equal(a.FailedIn, []string{coverage.EnvironmentLabel(coverage.Unrecorded)}) {
		t.Errorf("%+v", a)
	}
}

func TestTheStoredFile(t *testing.T) {
	ws := t.TempDir()
	record(t, ws, run(coverage.NoEnvironment, 1, map[string]bool{"/a": false}), run(after, 2, map[string]bool{"/a": true}))
	path := filepath.Join(coverage.DirPath(ws), coverage.Key(spec))
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		SchemaVersion    string
		OperationResults map[string]struct{ LastPassed bool }
		Environments     map[string]json.RawMessage
	}
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	// older releases read operationResults: the latest run, as before
	if file.SchemaVersion != "1" || !file.OperationResults["GET /a"].LastPassed || len(file.Environments) != 2 || strings.Contains(string(data), "FailedIn") {
		t.Errorf("%s", data)
	}

	newer := strings.Replace(string(data), `"schemaVersion": "1"`, `"schemaVersion": "2"`, 1)
	if err := os.WriteFile(path, []byte(newer), 0o600); err != nil {
		t.Fatal(err)
	}
	stored := coverage.Load(ws, spec)
	stored.Record(run(after, 3, map[string]bool{"/a": true}))
	if err := coverage.Save(ws, stored); err == nil || !strings.Contains(err.Error(), "newer release") {
		t.Errorf("a file of a newer version must not be replaced: %v", err)
	}
	if now, _ := os.ReadFile(path); string(now) != newer {
		t.Error("it was changed")
	}
}

func TestEnvironmentKey(t *testing.T) {
	ws := t.TempDir()
	inside := filepath.Join(ws, "environments", "after.yaml")
	outside := filepath.Join(t.TempDir(), "after.yaml")
	for _, p := range []string{inside, outside} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if got := coverage.EnvironmentKey(ws, inside); got != after {
		t.Errorf("%q", got)
	}
	t.Chdir(ws)
	if got := coverage.EnvironmentKey(".", "environments/after.yaml"); got != after {
		t.Errorf("relative: %q", got)
	}
	if got := coverage.EnvironmentKey(ws, outside); got == after || !strings.HasSuffix(got, "/after.yaml") {
		t.Errorf("outside: %q", got)
	}
	if coverage.EnvironmentKey(ws, "") != coverage.NoEnvironment {
		t.Error("none")
	}
}
