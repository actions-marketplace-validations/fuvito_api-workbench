package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/executor"
	"github.com/fuvito/api-workbench/packages/core/scenario"
	"github.com/fuvito/api-workbench/packages/core/serialization"
)

// The app sends a scenario's cookies back on later steps; clrsig does not. So one file can pass on
// one side and fail on the other.
func TestScenarioCookies_AppReplaysThemTheCommandLineDoesNot_KnownGap(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/login" {
			http.SetCookie(w, &http.Cookie{Name: "session", Value: "s1", Path: "/"})
			return
		}
		if _, err := r.Cookie("session"); err != nil {
			w.WriteHeader(http.StatusUnauthorized)
		}
	}))
	defer srv.Close()
	file := `schemaVersion: "1"
title: Session
steps:
  - label: Log in
    request: { method: GET, url: "` + srv.URL + `/login" }
    assertions: [{ type: status, operator: eq, expected: 200 }]
  - label: Without the cookie
    request: { method: GET, url: "` + srv.URL + `/me" }
    assertions: [{ type: status, operator: eq, expected: 401 }]
`

	ss, ws := newSS(t)
	path := writeFile(t, filepath.Join(ws.workspacePath, "scenarios", "session.yaml"), file)
	app := ss.RunScenario(path, "", 0)
	if app.Error != "" || app.Passed || app.Steps[1].StatusCode != http.StatusOK {
		t.Errorf("the app is expected to replay the cookie: %+v", app)
	}

	sc, err := serialization.ParseScenario([]byte(file), "yaml")
	if err != nil {
		t.Fatal(err)
	}
	// executor.Options without WithCookies is how clrsig builds its executor.
	cli := scenario.New(executor.New(executor.Options{})).Run(context.Background(), sc, nil)
	if !cli.Passed {
		t.Errorf("the command line is expected to send no cookie: %+v", cli)
	}
}
