package history_test

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/history"
)

func envFile(path string) history.RunEnvironment {
	return history.RunEnvironment{State: history.EnvFile, Path: path, Name: path}
}

// run builds a logged run from a short code: pass, fail, partpass, partfail, stop, notrun.
func run(id int64, env, code string) history.ScenarioRunRecord {
	r := history.ScenarioRunRecord{ID: id, ScenarioPath: "s", ScenarioMark: "m"}
	switch env {
	case "": // not recorded
	case "none":
		r.Environment.State = history.EnvNone
	default:
		r.Environment = envFile(env)
	}
	if strings.HasPrefix(code, "part") {
		r.FromStep, code = 1, strings.TrimPrefix(code, "part")
	}
	switch code {
	case "pass":
		r.Status, r.Passed = history.RunPassed, true
	case "fail":
		r.Status = history.RunFailed
	case "stop":
		r.Status, r.Cancelled = history.RunStopped, true
	case "notrun":
		r.Status = history.RunNotRun
	}
	return r
}

// describe lists each standing as env=current(+partial)(+notrun) by run ID.
func describe(standings []history.Standing) string {
	var parts []string
	for _, s := range standings {
		text := s.Latest.Environment.Key() + "="
		switch {
		case s.Current == nil:
			text += "unproven"
		case s.Failed():
			text += fmt.Sprintf("failed%d", s.Current.ID)
		default:
			text += fmt.Sprintf("passed%d", s.Current.ID)
		}
		if s.Partial != nil {
			text += fmt.Sprintf(" partial%d", s.Partial.ID)
		}
		if s.NotRun != nil {
			text += fmt.Sprintf(" notrun%d", s.NotRun.ID)
		}
		parts = append(parts, text)
	}
	return strings.Join(parts, "; ")
}

func TestStandings(t *testing.T) {
	a, b := "a", "b"
	for name, tc := range map[string]struct {
		runs []history.ScenarioRunRecord
		want string
	}{
		"a pass elsewhere keeps the failure":  {[]history.ScenarioRunRecord{run(1, a, "fail"), run(2, b, "pass")}, "file:a=failed1; file:b=passed2"},
		"a full pass clears it":               {[]history.ScenarioRunRecord{run(1, a, "fail"), run(2, a, "pass")}, "file:a=passed2"},
		"a partial pass does not":             {[]history.ScenarioRunRecord{run(1, a, "fail"), run(2, a, "partpass")}, "file:a=failed1 partial2"},
		"nor a stopped run":                   {[]history.ScenarioRunRecord{run(1, a, "fail"), run(2, a, "stop")}, "file:a=failed1 partial2"},
		"nor a run that sent nothing":         {[]history.ScenarioRunRecord{run(1, a, "fail"), run(2, a, "notrun")}, "file:a=failed1 notrun2"},
		"a partial failure counts":            {[]history.ScenarioRunRecord{run(1, a, "pass"), run(2, a, "partfail")}, "file:a=failed2"},
		"a later full run clears the marks":   {[]history.ScenarioRunRecord{run(1, a, "partpass"), run(2, a, "notrun"), run(3, a, "pass")}, "file:a=passed3"},
		"a partial pass alone proves nothing": {[]history.ScenarioRunRecord{run(1, a, "partpass")}, "file:a=unproven partial1"},
		"no environment is its own group":     {[]history.ScenarioRunRecord{run(1, "none", "fail"), run(2, a, "pass")}, "none=failed1; file:a=passed2"},
		"order of the input does not matter":  {[]history.ScenarioRunRecord{run(2, a, "pass"), run(1, a, "fail")}, "file:a=passed2"},
		"unrecorded stays until a full run":   {[]history.ScenarioRunRecord{run(1, "", "fail"), run(2, a, "partpass"), run(3, b, "notrun")}, "=failed1; file:a=unproven partial2; file:b=unproven notrun3"},
		"then it is left to the log":          {[]history.ScenarioRunRecord{run(1, "", "fail"), run(2, b, "pass")}, "file:b=passed2"},
	} {
		if got := describe(history.Standings(tc.runs)); got != tc.want {
			t.Errorf("%s: got %q, want %q", name, got, tc.want)
		}
	}
}

func TestStandingsKeepScenariosApart(t *testing.T) {
	other := run(2, "", "pass")
	other.ScenarioPath = "other"
	third := run(3, "a", "pass")
	third.ScenarioPath = "other"
	got := history.Standings([]history.ScenarioRunRecord{run(1, "", "fail"), other, third})
	if describe(got) != "=failed1; file:a=passed3" {
		t.Errorf("only the scenario that ran again loses its unrecorded result: %q", describe(got))
	}
}

func TestSummarizeEnvironments(t *testing.T) {
	second := run(3, "b", "pass")
	second.ScenarioPath = "t"
	third := run(4, "b", "notrun")
	third.ScenarioPath = "u"
	got := history.SummarizeEnvironments(history.Standings([]history.ScenarioRunRecord{
		run(1, "a", "fail"), run(2, "b", "pass"), second, third,
	}))
	if len(got) != 2 || got[0].Environment.Path != "a" || got[0].Failed != 1 || got[0].Scenarios != 1 {
		t.Fatalf("failures come first: %+v", got)
	}
	if b := got[1]; b.Scenarios != 3 || b.Passed != 2 || b.Failed != 0 || b.Incomplete != 1 || b.LastNotRun != 1 {
		t.Errorf("b: %+v", b)
	}
}

func TestNotesFor(t *testing.T) {
	kinds := func(runs ...history.ScenarioRunRecord) string {
		var out []string
		for _, n := range history.NotesFor(runs, runs[len(runs)-1].ID) {
			text := string(n.Kind) + ":" + n.Other.Environment.Key()
			if n.Changed {
				text += " changed"
			}
			out = append(out, text)
		}
		return strings.Join(out, "; ")
	}
	edited := func(r history.ScenarioRunRecord) history.ScenarioRunRecord { r.ScenarioMark = "other"; return r }
	specAdded := func(r history.ScenarioRunRecord) history.ScenarioRunRecord { r.SpecMark = "spec"; return r }
	unmarked := func(r history.ScenarioRunRecord) history.ScenarioRunRecord { r.ScenarioMark = ""; return r }
	for name, tc := range map[string]struct{ got, want string }{
		"failed elsewhere":                 {kinds(run(1, "a", "fail"), run(2, "b", "pass")), "failed-elsewhere:file:a"},
		"and the scenario changed":         {kinds(run(1, "a", "fail"), edited(run(2, "b", "pass"))), "failed-elsewhere:file:a changed"},
		"a spec was added":                 {kinds(run(1, "a", "fail"), specAdded(run(2, "b", "pass"))), "failed-elsewhere:file:a changed"},
		"no mark, no claim":                {kinds(run(1, "a", "fail"), unmarked(run(2, "b", "pass"))), "failed-elsewhere:file:a"},
		"a partial pass leaves it":         {kinds(run(1, "a", "fail"), run(2, "a", "partpass")), "still-failed:file:a"},
		"fixed, unchanged: nothing to say": {kinds(run(1, "a", "fail"), run(2, "a", "pass")), ""},
		"replaced by a changed scenario":   {kinds(run(1, "a", "fail"), edited(run(2, "a", "pass"))), "replaced-changed:file:a changed"},
		"an unrecorded failure leaves":     {kinds(run(1, "", "fail"), run(2, "a", "pass")), "unrecorded-failure:"},
		"a failing run has no notes":       {kinds(run(1, "a", "fail"), run(2, "b", "fail")), ""},
		"nor one that sent nothing":        {kinds(run(1, "a", "fail"), run(2, "b", "notrun")), ""},
		"nothing failed before":            {kinds(run(1, "a", "pass"), run(2, "b", "pass")), ""},
	} {
		if tc.got != tc.want {
			t.Errorf("%s: got %q, want %q", name, tc.got, tc.want)
		}
	}
}

// The run log of v0.20.2 must be readable after the upgrade, and that release, which names its
// columns, must still be able to read and write the upgraded table.
func TestRunLogUpgradeKeepsOldRowsAndOldReleases(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.Exec(query, args...); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
	}
	exec(`CREATE TABLE scenario_runs (
		id INTEGER PRIMARY KEY AUTOINCREMENT, executed_at TEXT NOT NULL,
		workspace_path TEXT NOT NULL DEFAULT '', scenario_path TEXT NOT NULL DEFAULT '',
		title TEXT NOT NULL DEFAULT '', passed INTEGER NOT NULL DEFAULT 0,
		duration_ms INTEGER NOT NULL DEFAULT 0, step_total INTEGER NOT NULL DEFAULT 0,
		step_passed INTEGER NOT NULL DEFAULT 0, step_failed INTEGER NOT NULL DEFAULT 0,
		step_skipped INTEGER NOT NULL DEFAULT 0, steps_json TEXT NOT NULL DEFAULT '[]')`)
	const oldInsert = `INSERT INTO scenario_runs (executed_at, workspace_path, scenario_path, title, passed, duration_ms,
		step_total, step_passed, step_failed, step_skipped, steps_json)
		VALUES ('2026-11-01T00:00:00Z','/ws','s','old',?,1,1,0,1,0,'[{"label":"x"}]')`
	exec(oldInsert, 0)

	store, err := history.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	seed := int64(0)
	if _, err := store.RecordScenarioRun(history.ScenarioRunRecord{
		WorkspacePath: "/ws", ScenarioPath: "s", Status: history.RunPassed, Passed: true,
		Environment: history.RunEnvironment{State: history.EnvFile, Path: "environments/a.yaml", Name: "a", Temporary: true},
		Targets:     []string{"http://localhost:1"}, FromStep: 2, Cancelled: true, Seed: &seed, ScenarioMark: "m", SpecMark: "n",
	}); err != nil {
		t.Fatal(err)
	}
	store.Close()
	// opening again must not fail on columns that are already there
	if store, err = history.Open(path); err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	exec(oldInsert, 1)
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM (SELECT id, executed_at, workspace_path, scenario_path, title, passed,
		duration_ms, step_total, step_passed, step_failed, step_skipped, steps_json FROM scenario_runs)`).Scan(&n); err != nil || n != 3 {
		t.Fatalf("old release: %d rows, %v", n, err)
	}

	runs, err := store.RecentScenarioRuns("/ws", 10)
	if err != nil || len(runs) != 3 {
		t.Fatalf("%v %+v", err, runs)
	}
	oldPass, recorded, oldFail := runs[0], runs[1], runs[2]
	if oldFail.Outcome() != history.RunFailed || oldPass.Outcome() != history.RunPassed || oldFail.Environment.State != history.EnvUnrecorded || oldFail.Seed != nil || len(oldFail.Steps) != 1 {
		t.Errorf("old rows: %+v %+v", oldFail, oldPass)
	}
	if e := recorded.Environment; e.Path != "environments/a.yaml" || !e.Temporary || recorded.FromStep != 2 || !recorded.Cancelled ||
		recorded.Seed == nil || *recorded.Seed != 0 || len(recorded.Targets) != 1 || recorded.ScenarioMark != "m" || recorded.SpecMark != "n" {
		t.Errorf("recorded row: %+v", recorded)
	}
	all, err := store.AllScenarioRuns("/ws")
	one, err2 := store.ScenarioRunsOf("/ws", "s")
	none, _ := store.ScenarioRunsOf("/ws", "absent")
	if err != nil || err2 != nil || len(all) != 3 || len(one) != 3 || len(none) != 0 || all[2].Steps != nil {
		t.Errorf("all %d, one %d, none %d, %v %v", len(all), len(one), len(none), err, err2)
	}
}

func TestMarker(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.key")
	first, err := history.OpenMarker(path)
	if err != nil {
		t.Fatal(err)
	}
	again, err := history.OpenMarker(path)
	if err != nil {
		t.Fatal(err)
	}
	other, err := history.OpenMarker(filepath.Join(t.TempDir(), "history.key"))
	if err != nil {
		t.Fatal(err)
	}
	mark := first.Mark([]byte("password: x"))
	if mark == "" || mark != again.Mark([]byte("password: x")) || mark == again.Mark([]byte("password: y")) {
		t.Error("the same key must give the same mark for the same content only")
	}
	if mark == other.Mark([]byte("password: x")) {
		t.Error("another key must give another mark")
	}
	if first.Mark([]byte("ab"), []byte("c")) == first.Mark([]byte("a"), []byte("bc")) {
		t.Error("where one part ends must count")
	}
	var missing *history.Marker
	if missing.Mark([]byte("x")) != "" || first.Mark() != "" {
		t.Error("nothing to mark gives no mark")
	}
	if err := os.WriteFile(path, []byte("short"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := history.OpenMarker(path); err == nil {
		t.Error("a damaged key must be refused")
	}
}
