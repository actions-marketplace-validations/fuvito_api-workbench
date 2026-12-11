package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// What a server answers is a value, never a reference: a --setup extraction must not make clrsig
// read one of the process's variables and send it.
func TestSetupExtractionFromAServerIsNotExpanded(t *testing.T) {
	t.Setenv("CLRSIG_TEST_PRIVATE", "private-process-value")
	var mu sync.Mutex
	var seen []string
	reply := "${CLRSIG_TEST_PRIVATE}"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen = append(seen, r.URL.Path+" "+r.Header.Get("Authorization"))
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"token":"` + reply + `"}`))
	}))
	defer srv.Close()
	dir := t.TempDir()
	write := func(name, text string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(strings.ReplaceAll(text, "SERVER", srv.URL)), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	setup := write("setup.yaml", "schemaVersion: \"1\"\ntitle: login\nsteps:\n  - label: login\n    request: {method: GET, url: SERVER/login}\n    extractions:\n      - {name: token, source: jsonpath, path: \"$.token\"}\n")
	spec := write("spec.yaml", "openapi: 3.0.3\ninfo: {title: t, version: \"1\"}\ncomponents:\n  securitySchemes:\n    b: {type: http, scheme: bearer}\npaths:\n  /secure:\n    get:\n      security: [{b: []}]\n      responses:\n        \"200\": {description: ok}\n")

	env := write("env.yaml", `schemaVersion: "1"
name: e
variables:
  - {name: other, value: "7777123"}
`)

	out, _ := runGuide(t, "conform", spec, "--base-url", srv.URL, "--setup", setup, "--no-config")
	for _, answer := range []string{`{{other}}`, `{{$calc other * 1}}`} {
		reply = answer
		more, _ := runGuide(t, "conform", spec, "--base-url", srv.URL, "--setup", setup, "--env", env, "--no-config")
		out += more
	}

	mu.Lock()
	defer mu.Unlock()
	for _, request := range seen {
		if strings.Contains(request, "private-process-value") || strings.Contains(request, "7777123") {
			t.Errorf("the server received a process variable it asked for: %q\n%s", request, out)
		}
	}
	if len(seen) < 2 {
		t.Fatalf("the check did not run: %v\n%s", seen, out)
	}
}
