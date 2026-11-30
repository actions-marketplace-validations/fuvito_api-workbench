package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Known gap (CS-RUN-039, B-167 phase 2): the write rule looks at the method only. A GET step with a
// multipart file field sends any file the server's user can read, from outside the project too, to
// any address. When file limits are built, this test must change to expect a refusal.
func TestMCPRunScenarioGetCanSendAnyFile_KnownGap(t *testing.T) {
	var method, body string
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		method, body = r.Method, string(data)
	}))
	defer srv.Close()

	outside := filepath.Join(t.TempDir(), "outside.txt")
	if err := os.WriteFile(outside, []byte("not-part-of-the-project"), 0o600); err != nil {
		t.Fatal(err)
	}
	project := t.TempDir()
	t.Chdir(project)
	text := "schemaVersion: \"1\"\ntitle: s\nsteps:\n  - label: read\n    request:\n      method: GET\n      url: " + srv.URL +
		"\n      body:\n        type: multipart\n        content: '[{\"n\":\"f\",\"t\":\"file\",\"v\":\"" + filepath.ToSlash(outside) + "\"}]'\n"
	if err := os.WriteFile("s.yaml", []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}

	out, err := mcpRunScenario(toJSON(t, map[string]any{"scenario": "s.yaml"}), mcpWritePolicy{})
	if err != nil {
		t.Fatal(err)
	}
	if method != http.MethodGet || !strings.Contains(body, "not-part-of-the-project") {
		t.Errorf("the gap has changed: %s %q\n%s", method, body, out)
	}
}
