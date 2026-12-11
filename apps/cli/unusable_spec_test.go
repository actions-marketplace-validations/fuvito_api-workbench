package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func specTargetServer(t *testing.T) (url string, hits *int) {
	t.Helper()
	hits = new(int)
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { *hits++ }))
	t.Cleanup(srv.Close)
	return srv.URL, hits
}

// Up to 0.16.0 a spec that could not be loaded was a warning: the scenarios ran without the check
// that was asked for and could pass.
func TestRunSendsNothingWhenASpecCannotBeUsed(t *testing.T) {
	url, hits := specTargetServer(t)
	dir := t.TempDir()
	named := func(spec string) string {
		return strings.Replace(scenarioYAML(url), "title: \"ping\"", "title: \"ping\"\nspecFile: "+spec, 1)
	}
	writeFiles(t, dir, map[string]string{
		"plain.yaml":   scenarioYAML(url),
		"typo.yaml":    named("not-there.yaml"),
		"broken.yaml":  "openapi: [",
		"badspec.yaml": named("broken.yaml"),
		"api.yaml":     minimalSpec,
	})
	file := func(n string) string { return filepath.Join(dir, n) }

	for name, args := range map[string][]string{
		"--spec does not exist":                  {"run", file("plain.yaml"), "--spec", file("no.yaml")},
		"--spec cannot be parsed":                {"run", file("plain.yaml"), "--spec", file("broken.yaml")},
		"specFile does not exist":                {"run", file("typo.yaml")},
		"specFile cannot be parsed":              {"run", file("badspec.yaml")},
		"one of several, so the others wait too": {"run", file("plain.yaml"), file("typo.yaml")},
	} {
		out, err := exec(t, args...)
		if err == nil || !strings.Contains(err.Error(), "nothing was run") || strings.Contains(out, "PASSED") {
			t.Errorf("%s: want an error and no pass: %v\n%s", name, err, out)
		}
		if code, ok := err.(*exitError); ok && code.code != 2 {
			t.Errorf("%s: exit %d, want 2", name, code.code)
		}
	}
	if *hits != 0 {
		t.Errorf("no request may be sent, the server got %d", *hits)
	}

	// a --spec that works replaces a specFile that does not
	if out, err := exec(t, "run", file("typo.yaml"), "--spec", file("api.yaml")); err != nil || *hits == 0 {
		t.Errorf("--spec should replace the broken specFile: %v\n%s", err, out)
	}
}

func TestBundleRunSendsNothingWhenASpecCannotBeUsed(t *testing.T) {
	url, hits := specTargetServer(t)
	doc := fmt.Sprintf("schemaVersion: \"1\"\nscenarios:\n  - title: Fine\n    steps:\n      - {label: a, request: {method: GET, url: \"%s/a\"}}\n  - title: Typo\n    specFile: http://127.0.0.1:1/openapi.yaml\n    steps:\n      - {label: b, request: {method: GET, url: \"%s/b\"}}\n", url, url)
	bundlePath := writeTempFile(t, "b.yaml", doc)
	for name, args := range map[string][]string{
		"a scenario's specFile": {"bundle", "run", bundlePath},
		"--spec":                {"bundle", "run", bundlePath, "--spec", filepath.Join(t.TempDir(), "no.yaml")},
	} {
		out, err := execBundle(t, args...)
		if err == nil || strings.Contains(out, "scenarios passed") {
			t.Errorf("%s: want an error and no pass: %v\n%s", name, err, out)
		}
	}
	if *hits != 0 {
		t.Errorf("no request may be sent, the server got %d", *hits)
	}
}
