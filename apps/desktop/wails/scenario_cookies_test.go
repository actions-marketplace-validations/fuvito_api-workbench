package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

// A session cookie is carried only by a step that asks for it, as in clrsig run, so one file gives
// one result in both and "refused without the cookie" can be asserted.
func TestRunScenario_SendsACookieOnlyWhenAStepSetsIt(t *testing.T) {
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
    extractions: [{ name: sessionCookie, source: header, path: Set-Cookie }]
  - label: Without the cookie
    request: { method: GET, url: "` + srv.URL + `/me" }
    assertions: [{ type: status, operator: eq, expected: 401 }]
  - label: With the cookie
    request: { method: GET, url: "` + srv.URL + `/me", headers: [{ name: Cookie, value: "{{sessionCookie}}" }] }
    assertions: [{ type: status, operator: eq, expected: 200 }]
`
	ss, ws := newSS(t)
	res := ss.RunScenario(writeFile(t, filepath.Join(ws.workspacePath, "scenarios", "session.yaml"), file), "", 0)
	if res.Error != "" || !res.Passed {
		t.Fatalf("run: %+v", res)
	}
	// B-226: a passed assertion says what it checked, not a bare tick.
	if got := res.Steps[1].Assertions[0].Message; got != "status eq 401" {
		t.Errorf("passed assertion text = %q", got)
	}
}
