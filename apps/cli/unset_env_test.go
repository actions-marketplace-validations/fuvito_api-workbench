package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// B-181: no command sends a request that uses an unset ${NAME}. Each case counts what reached the
// server.
func TestNoCommandSendsAnUnsetEnvironmentReference(t *testing.T) {
	os.Unsetenv("CLRSIG_TEST_UNSET")
	var mu sync.Mutex
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		got = append(got, r.Method+" "+r.URL.String()+" "+r.Header.Get("X-T")+r.Header.Get("Authorization"))
		mu.Unlock()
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
	env := write("env.yaml", "schemaVersion: \"1\"\nname: e\nvariables:\n  - name: token\n    value: \"${CLRSIG_TEST_UNSET}\"\n    secret: true\n")
	uses := write("uses.yaml", "schemaVersion: \"1\"\ntitle: s\nsteps:\n  - label: pay\n    request:\n      method: POST\n      url: SERVER/pay\n      headers:\n        - {name: X-T, value: \"{{token}}\"}\n")
	other := write("other.yaml", "schemaVersion: \"1\"\ntitle: s\nsteps:\n  - label: health\n    request: {method: GET, url: SERVER/health}\n")
	request := write("request.yaml", "schemaVersion: \"1\"\ntitle: r\nmethod: POST\nurl: SERVER/pay\nheaders:\n  - {name: X-T, value: \"{{token}}\"}\n")
	bundle := write("bundle.yaml", `schemaVersion: "1"
title: b
environments:
  - file: e
    name: e
    variables:
      - {name: token, value: "${CLRSIG_TEST_UNSET}"}
scenarios:
  - file: s
    title: s
    steps:
      - label: pay
        request:
          schemaVersion: "1"
          method: POST
          url: SERVER/pay
          headers:
            - {name: X-T, value: "{{token}}"}
`)
	spec := write("spec.yaml", "openapi: 3.0.3\ninfo: {title: t, version: \"1\"}\ncomponents:\n  securitySchemes:\n    b: {type: http, scheme: bearer}\npaths:\n  /secure:\n    get:\n      security: [{b: []}]\n      responses:\n        \"200\": {description: ok}\n")

	sent := func(args ...string) ([]string, string, int) {
		mu.Lock()
		got = nil
		mu.Unlock()
		out, code := runGuide(t, args...)
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), got...), out, code
	}

	for name, args := range map[string][]string{
		"run":        {"run", uses, "--env", env, "--no-config"},
		"bundle run": {"bundle", "run", bundle},
		"request":    {"request", request, "--env", env},
		"conform":    {"conform", spec, "--base-url", srv.URL, "--env", env, "--no-config"},
	} {
		if name == "conform" {
			// the credential the generated request asks for
			args[5] = write("conform-env.yaml", "schemaVersion: \"1\"\nname: e\nvariables:\n  - {name: token, value: \"${CLRSIG_TEST_UNSET}\"}\n")
		}
		requests, out, code := sent(args...)
		if len(requests) != 0 || code != 1 || !strings.Contains(out, "CLRSIG_TEST_UNSET is not set, and the request uses \"token\"") {
			t.Errorf("%s: sent %v, exit %d\n%s", name, requests, code, out)
		}
	}

	// an unset value nothing uses still only warns
	if requests, out, code := sent("run", other, "--env", env, "--no-config"); len(requests) != 1 || code != 0 || !strings.Contains(out, "warning: environment variable CLRSIG_TEST_UNSET is not set") {
		t.Errorf("unused: sent %v, exit %d\n%s", requests, code, out)
	}
	// a value given for the run is used
	if requests, out, code := sent("run", uses, "--env", env, "--var", "token=given", "--no-config"); len(requests) != 1 || !strings.Contains(requests[0], "given") || code != 0 {
		t.Errorf("--var: sent %v, exit %d\n%s", requests, code, out)
	}
	// and so is the process variable once it is set
	t.Setenv("CLRSIG_TEST_UNSET", "from-process")
	if requests, out, code := sent("run", uses, "--env", env, "--no-config"); len(requests) != 1 || !strings.Contains(requests[0], "from-process") || code != 0 {
		t.Errorf("set: sent %v, exit %d\n%s", requests, code, out)
	}
	os.Unsetenv("CLRSIG_TEST_UNSET")

	// the missing value is named by the listing, which sends nothing
	requests, out, _ := sent("conform", spec, "--base-url", srv.URL, "--env", filepath.Join(dir, "conform-env.yaml"), "--list", "--no-config")
	if len(requests) != 0 || !strings.Contains(out, "MISS") {
		t.Errorf("--list: %v\n%s", requests, out)
	}
	// negative probes that would carry the text are not sent either
	requests, out, _ = sent("conform", spec, "--base-url", srv.URL, "--env", filepath.Join(dir, "conform-env.yaml"), "--negative", "--no-config", "-f", "json")
	for _, r := range requests {
		if strings.Contains(r, "CLRSIG_TEST_UNSET") {
			t.Errorf("probe carried the reference: %s", r)
		}
	}
	// the warning on standard error comes first, so the report is taken from its own opening line
	if !json.Valid([]byte(out[strings.Index(out, "\n{")+1 : strings.LastIndex(out, "}")+1])) {
		t.Errorf("json: %s", out)
	}

	// mcp run_scenario
	mu.Lock()
	got = nil
	mu.Unlock()
	arguments, _ := json.Marshal(map[string]any{"scenario": uses, "envFile": env, "allowWrites": true})
	text, err := mcpRunScenario(arguments, mcpWritePolicy{allowed: true})
	mu.Lock()
	defer mu.Unlock()
	if len(got) != 0 || err != nil || !strings.Contains(text, "CLRSIG_TEST_UNSET is not set") {
		t.Errorf("mcp: sent %v, %v\n%s", got, err, text)
	}
}
