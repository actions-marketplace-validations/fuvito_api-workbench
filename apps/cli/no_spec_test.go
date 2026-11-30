package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A run without a spec is a normal way to validate a contract: every report says so as information,
// and neither the verdict nor the exit code changes. A run with a spec says nothing of the kind.
func TestEveryRunReportSaysThatNoSpecWasUsed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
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
	step := "steps:\n  - label: a\n    request: {method: GET, url: SERVER/a}\n"
	asserted := write("asserted.yaml", "schemaVersion: \"1\"\ntitle: s\n"+step+"    assertions:\n      - {type: status, operator: eq, expected: 200}\n")
	bare := write("bare.yaml", "schemaVersion: \"1\"\ntitle: s\n"+step)
	write("spec.yaml", "openapi: 3.0.3\ninfo: {title: t, version: \"1\"}\npaths:\n  /a:\n    get:\n      responses:\n        \"200\": {description: ok}\n")
	bound := write("bound.yaml", "schemaVersion: \"1\"\ntitle: s\nspecFile: spec.yaml\n"+step)

	const none = "Spec: none used; responses were checked by your assertions only"
	const nothing = "Spec: none used, and there are no assertions"
	for format, want := range map[string]string{
		"text": none, "markdown": none, "html": none, "junit": none,
		"json": `"specUsed": false`, "github": "Scenarios run without a spec: 1.",
	} {
		out, code := runGuide(t, "run", asserted, "-f", format, "--no-config")
		if code != 0 || !strings.Contains(out, want) || strings.Contains(out, "::warning") {
			t.Errorf("%s: exit %d, want %q\n%s", format, code, want, out)
		}
		out, _ = runGuide(t, "run", bound, "-f", format, "--no-config")
		if strings.Contains(out, "none used") || strings.Contains(out, "without a spec") || strings.Contains(out, `"specUsed": false`) {
			t.Errorf("%s with a spec: %s", format, out)
		}
	}
	if out, code := runGuide(t, "run", bare, "--no-config"); code != 0 || !strings.Contains(out, nothing) {
		t.Errorf("no assertions: exit %d\n%s", code, out)
	}
}
